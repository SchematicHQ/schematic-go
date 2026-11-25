package datastream

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	schematicdatastreamws "github.com/schematichq/schematic-datastream-ws"
	schematicgo "github.com/schematichq/schematic-go"
	"github.com/schematichq/schematic-go/core"
	"github.com/schematichq/schematic-go/rulesengine"
	"github.com/schematichq/schematic-go/tracing"
	"go.opentelemetry.io/otel/codes"
)

func NewDataStreamClient(options DataStreamClientOptions, configurationOptions *core.DatastreamOptions) *DataStreamClient {
	// Provide default configuration options if nil is passed
	if configurationOptions == nil {
		configurationOptions = &core.DatastreamOptions{
			CacheTTL: defaultTTL,
		}
	}

	// Build a shared Redis client (if configured) for all cache providers
	redisClient := buildRedisClient(configurationOptions, options.Logger)

	// Get or create cache providers based on options
	companyCacheProvider, userCacheProvider := getCacheProviders(options, configurationOptions, redisClient)

	if companyCacheProvider == nil || userCacheProvider == nil {
		panic("failed to create cache providers")
	}

	// Create flag cache based on configuration - use Redis if configured, otherwise local cache
	flagCacheProvider := options.FlagCache
	if flagCacheProvider == nil {
		flagCacheProvider = buildFlagCacheProvider(configurationOptions, redisClient)
	}

	// Build lookup cache providers for two-step ID resolution
	companyLookupCacheProvider := buildLookupCacheProvider(configurationOptions, redisClient)
	userLookupCacheProvider := buildLookupCacheProvider(configurationOptions, redisClient)

	// Compile the rules engine once per client; every flag check runs through it.
	// A failure here means the embedded WebAssembly module is unusable, which no
	// caller can recover from, so it is fatal in the same way as the cache
	// providers above.
	engine, err := rulesengine.NewEngine(context.Background())
	if err != nil {
		panic(fmt.Sprintf("failed to create rules engine: %v", err))
	}

	client := &DataStreamClient{
		tracers:            tracing.NewResolver(options.TracerProvider, options.TracingEnabled),
		engine:             engine,
		apiKey:             options.ApiKey,
		redisClient:        redisClient,
		cacheTTL:           configurationOptions.CacheTTL,
		logger:             options.Logger,
		flagsCacheProvider: flagCacheProvider,
		flagPageSize:       flagPageSize(configurationOptions.FlagPageSize),

		pendingCompanyRequests: make(map[string][]chan *rulesengine.Company),
		pendingUserRequests:    make(map[string][]chan *rulesengine.User),

		// Replicator mode configuration
		replicatorMode:        configurationOptions.ReplicatorMode,
		replicatorHealthURL:   configurationOptions.ReplicatorHealthURL,
		replicatorHealthCheck: configurationOptions.ReplicatorHealthCheck,
		replicatorReady:       false,
		replicatorHealthDone:  make(chan bool, 1),
	}

	// Initialize resourceCache instances (cacheVersion requires client to exist)
	client.companyCache = &resourceCache[*rulesengine.Company]{
		primaryCache: companyCacheProvider,
		lookupCache:  companyLookupCacheProvider,
		keyPrefix:    cacheKeyPrefixCompany,
		getID:        func(c *rulesengine.Company) string { return c.ID },
		getKeys:      func(c *rulesengine.Company) map[string]string { return c.Keys },
		idFromKeys:   companyIDFromKeys,
		cacheVersion: client.cacheVersion,
	}
	client.userCache = &resourceCache[*rulesengine.User]{
		primaryCache: userCacheProvider,
		lookupCache:  userLookupCacheProvider,
		keyPrefix:    cacheKeyPrefixUser,
		getID:        func(u *rulesengine.User) string { return u.ID },
		getKeys:      func(u *rulesengine.User) map[string]string { return u.Keys },
		cacheVersion: client.cacheVersion,
	}

	// Initialize WebSocket client if not in replicator mode and if BaseURL is provided
	if !client.replicatorMode && options.BaseURL != "" {
		wsClient, err := schematicdatastreamws.NewClient(schematicdatastreamws.ClientOptions{
			URL:                    options.BaseURL,
			ApiKey:                 options.ApiKey,
			MessageHandler:         client.handleWebSocketMessage,
			ConnectionReadyHandler: client.handleConnectionReady,
			Logger:                 client.logger,
			ExtraHeaders:           datastreamHandshakeHeaders(),
		})
		if err != nil {
			panic(fmt.Sprintf("failed to create WebSocket client: %v", err))
		}
		client.wsClient = wsClient
	}

	// Start replicator health checking if enabled
	if client.replicatorMode {
		go client.startReplicatorHealthCheck()
	}

	return client
}

// handleWebSocketMessage processes incoming WebSocket messages
func (c *DataStreamClient) handleWebSocketMessage(ctx context.Context, message *schematicdatastreamws.DataStreamResp) error {
	return c.handleMessageResponse(ctx, message)
}

// handleConnectionReady is called when the WebSocket connection is ready
func (c *DataStreamClient) handleConnectionReady(ctx context.Context) error {
	return c.getAllFlags(ctx)
}

func (c *DataStreamClient) Start() {
	// In replicator mode, we don't establish WebSocket connections
	// The external replicator handles all data streaming
	if c.replicatorMode {
		c.logger.Info(context.Background(), "Replicator mode enabled - skipping WebSocket connection")
		return
	}

	// Start the WebSocket client
	if c.wsClient != nil {
		c.wsClient.Start()
	}
}

func (c *DataStreamClient) sendWebSocketMessage(ctx context.Context, req *schematicdatastreamws.DataStreamReq) error {
	if c.wsClient == nil {
		return fmt.Errorf("webSocket client is not initialized")
	}

	message := c.packageMessage(req)
	return c.wsClient.SendMessage(message)
}

func (c *DataStreamClient) Close() {
	ctx := context.Background()
	defer func() {
		if r := recover(); r != nil {
			c.logger.Error(ctx, fmt.Sprintf("Fatal error occurred while closing client: %v", r))
		}
	}()

	// The engine holds a compiled module and its instances; release them however
	// we leave this function, including via the replicator-mode return below.
	defer func() {
		if c.engine != nil {
			if err := c.engine.Close(ctx); err != nil {
				c.logger.Error(ctx, fmt.Sprintf("Error closing rules engine: %v", err))
			}
		}
	}()

	// Stop replicator health checking if enabled
	if c.replicatorMode {
		c.logger.Info(ctx, "Stopping replicator health check")
		close(c.replicatorHealthDone)
		return
	}

	// Close WebSocket client if it exists
	if c.wsClient != nil {
		c.logger.Info(ctx, "Closing WebSocket connection")
		c.wsClient.Close()
	}

	c.logger.Info(ctx, "WebSocket connection closed")
}

// IsConnected reports whether the WebSocket connection is active.
//
// In replicator mode there is no WebSocket, and this reports the replicator's
// readiness instead, the same value IsCacheReady returns there. That behavior
// is kept for backward compatibility; to ask whether flag checks can be served
// from the cache, use IsCacheReady.
func (c *DataStreamClient) IsConnected() bool {
	if c.replicatorMode {
		return c.IsReplicatorReady()
	}

	if c.wsClient == nil {
		return false
	}

	return c.wsClient.IsConnected()
}

// IsReady reports whether the datastream has loaded its flags: in replicator
// mode, the replicator's readiness; otherwise, a connected WebSocket whose
// initial flag load has finished.
func (c *DataStreamClient) IsReady() bool {
	if c.replicatorMode {
		return c.IsReplicatorReady()
	}
	if c.wsClient == nil {
		return false
	}
	return c.wsClient.IsReady()
}

// IsCacheReady reports whether flag checks may be evaluated from the cache.
//
// In replicator mode this is the readiness from the replicator's last answer
// to a health poll: true once it reports its cache complete for the current
// cache version, false when it reports ready false, and false before it has
// answered at all. A poll that gets no answer changes nothing. While it is
// false, SchematicClient does not read the cache and answers flag checks from
// the API.
//
// Outside replicator mode the SDK fills its own cache over the WebSocket and
// fetches what it lacks on demand, so there is nothing to wait for and this
// returns true.
func (c *DataStreamClient) IsCacheReady() bool {
	if c.replicatorMode {
		return c.IsReplicatorReady()
	}
	return true
}

func (c *DataStreamClient) handleMessageResponse(ctx context.Context, message *schematicdatastreamws.DataStreamResp) error {
	if message == nil {
		return nil
	}

	if message.MessageType == schematicdatastreamws.MessageTypeError {
		return c.handleErrorMessage(ctx, message)
	}

	switch message.EntityType {
	case string(schematicdatastreamws.EntityTypeCompany):
		return c.handleCompanyMessage(ctx, message)
	case string(schematicdatastreamws.EntityTypeFlags):
		return c.handleFlagsMessage(ctx, message)
	case string(schematicdatastreamws.EntityTypeFlag):
		return c.handleFlagMessage(ctx, message)
	case string(schematicdatastreamws.EntityTypeUser):
		return c.handleUserMessage(ctx, message)
	default:
		return fmt.Errorf("received unknown entity type: %s", message.EntityType)
	}
}

// flagPageSize resolves the configured page size, falling back to the default
// when a caller left it unset or asked for a size that is not a page.
func flagPageSize(configured int) int {
	if configured < 1 {
		return defaultFlagSnapshotPageSize
	}
	return configured
}

func (c *DataStreamClient) handleFlagsMessage(ctx context.Context, resp *schematicdatastreamws.DataStreamResp) error {
	flags := resp.Data

	var flagsData []*rulesengine.Flag
	err := json.Unmarshal(flags, &flagsData)
	if err != nil {
		return fmt.Errorf("failed to unmarshal flags data: %v", err)
	}

	c.flagsMu.Lock()
	if resp.Pagination != nil {
		// A snapshot's first page starts the set over, so an interrupted
		// snapshot leaves nothing behind for the next one to count as present.
		if resp.Pagination.Page <= 1 {
			c.snapshotFlagKeys = nil
			c.snapshotNextPage = 1
		}

		// A page out of sequence means one went missing -- the transport drops
		// a message when its queue is full, and a snapshot is many messages.
		// Abandon the snapshot rather than complete one with a hole in it: the
		// delete below would take the missing page's flags out of the cache,
		// and nothing downstream could tell. Dropping the accumulation instead
		// leaves the cache a superset of the truth, and the caller waiting on
		// the snapshot times out and falls back to the API.
		if resp.Pagination.Page != c.snapshotNextPage {
			expected := c.snapshotNextPage
			c.snapshotFlagKeys = nil
			c.snapshotNextPage = 0
			c.flagsMu.Unlock()

			return fmt.Errorf("flags snapshot page %d arrived, expected %d: abandoning the snapshot", resp.Pagination.Page, expected)
		}
		c.snapshotNextPage = resp.Pagination.Page + 1
	}

	cacheKeys := c.snapshotFlagKeys
	for _, flag := range flagsData {
		cacheKey := c.flagCacheKey(flag.Key)
		if err := c.flagsCacheProvider.Set(ctx, cacheKey, flag, nil); err != nil {
			c.logger.Warn(ctx, fmt.Sprintf("Failed to cache flag '%s': %v", flag.Key, err))
		}
		cacheKeys = append(cacheKeys, cacheKey)
	}

	// Mid-snapshot: the pages still to come carry flags this one has not seen,
	// so deleting what is absent now would delete them, and releasing the
	// waiter now would hand it a partial set. Hold both until the last page.
	if resp.Pagination != nil && resp.Pagination.HasMore {
		c.snapshotFlagKeys = cacheKeys
		c.flagsMu.Unlock()

		return nil
	}

	// The last page completes the snapshot only if it carries the flag count
	// the server said it would. A page the transport dropped and replaced with
	// nothing would otherwise pass every check above.
	if resp.Pagination != nil && len(cacheKeys) != resp.Pagination.Total {
		got := len(cacheKeys)
		c.snapshotFlagKeys = nil
		c.snapshotNextPage = 0
		c.flagsMu.Unlock()

		return fmt.Errorf("flags snapshot carried %d flags, expected %d: abandoning the snapshot", got, resp.Pagination.Total)
	}

	c.snapshotFlagKeys = nil
	c.snapshotNextPage = 0
	c.flagsCacheProvider.DeleteMissing(ctx, cacheKeys, c.flagCacheScanPattern())
	c.flagsMu.Unlock()

	c.notifyPendingFlagRequest()

	return nil
}

// notifyPendingFlagRequest wakes the goroutine waiting on a flags fetch, if one
// is still waiting. The send happens under pendingFlagReqMu, which is also what
// getAllFlags closes its channel under: a waiter that has already given up has
// cleared the field before closing, so a handler that gets the lock afterwards
// sees nil rather than sending on a closed channel. The send is non-blocking
// for the same reason the company and user paths' are — a waiter that timed out
// between the two is nobody's reason to stall the message worker.
func (c *DataStreamClient) notifyPendingFlagRequest() {
	c.pendingFlagReqMu.Lock()
	defer c.pendingFlagReqMu.Unlock()

	if c.pendingFlagRequest == nil {
		return
	}
	select {
	case c.pendingFlagRequest <- true:
	default:
	}
}

func (c *DataStreamClient) handleFlagMessage(ctx context.Context, resp *schematicdatastreamws.DataStreamResp) error {
	flags := resp.Data

	var flag *rulesengine.Flag
	if err := json.Unmarshal(flags, &flag); err != nil {
		return fmt.Errorf("failed to unmarshal flags data: %v", err)
	}

	c.flagsMu.Lock()
	defer func() {
		c.flagsMu.Unlock()
		c.notifyPendingFlagRequest()
	}()

	cacheKey := c.flagCacheKey(flag.Key)
	switch resp.MessageType {
	case schematicdatastreamws.MessageTypeDelete:
		if err := c.flagsCacheProvider.Delete(ctx, cacheKey); err != nil {
			c.logger.Warn(ctx, fmt.Sprintf("Failed to delete flag from cache '%s': %v", cacheKey, err))
		}
	case schematicdatastreamws.MessageTypeFull:
		// For full messages, we replace the existing flag in the cache
		if err := c.flagsCacheProvider.Set(ctx, cacheKey, flag, nil); err != nil {
			c.logger.Warn(ctx, fmt.Sprintf("Failed to cache flag '%s': %v", flag.Key, err))
		}
	default:
		// Other message types are unhandled
		c.logger.Warn(ctx, fmt.Sprintf("Unhandled message type for flag: %s", resp.MessageType))
	}

	return nil
}

// Helper function to notify pending company requests
func (c *DataStreamClient) notifyPendingCompanyRequests(_ context.Context, keys map[string]string, company *rulesengine.Company) {
	// Notify all goroutines waiting for this company
	c.pendingCompReqMu.Lock()
	defer c.pendingCompReqMu.Unlock()

	cacheKeys := make([]string, 0, len(keys)+1)
	for key, value := range keys {
		cacheKeys = append(cacheKeys, c.resourceKeyToCacheKey(cacheKeyPrefixCompany, key, value))
	}
	// The payload's keys never include its ID, so a request made by ID would
	// otherwise wait out its timeout.
	if company != nil && company.ID != "" {
		cacheKeys = append(cacheKeys, c.resourceKeyToCacheKey(cacheKeyPrefixCompany, companyIDKey, company.ID))
	}

	// For each relevant key, notify all waiting channels
	for _, cacheKey := range cacheKeys {
		// Check if there are channels waiting for this key
		if channels, ok := c.pendingCompanyRequests[cacheKey]; ok {
			for _, ch := range channels {
				// Non-blocking send - if the channel is full, we'll just continue
				select {
				case ch <- company:
				default:
				}
			}

			// Remove this set of channels as they've been notified
			delete(c.pendingCompanyRequests, cacheKey)
		}
	}
}

func (c *DataStreamClient) handleCompanyMessage(ctx context.Context, resp *schematicdatastreamws.DataStreamResp) error {
	if resp.MessageType == schematicdatastreamws.MessageTypePartial {
		return c.handlePartialCompanyMessage(ctx, resp)
	}

	var company *rulesengine.Company
	err := json.Unmarshal(resp.Data, &company)
	if err != nil {
		return fmt.Errorf("failed to unmarshal company data: %v", err)
	}

	if company == nil {
		return nil
	}

	if resp.MessageType == schematicdatastreamws.MessageTypeDelete {
		c.companyMu.Lock()
		c.companyCache.deleteEntity(ctx, company, c.logger)
		c.companyMu.Unlock()
		return nil
	}

	c.companyMu.Lock()
	cacheResults, err := c.cacheCompanyForKeys(ctx, company, false)
	c.companyMu.Unlock()

	if err != nil {
		return err
	}

	// Check for cache errors and log warnings
	for cacheKey, cacheErr := range cacheResults {
		if cacheErr != nil {
			c.logger.Warn(ctx, fmt.Sprintf("Cache error for company key '%s': %v", cacheKey, cacheErr))
		}
	}

	// Notify pending requests with the company data
	c.notifyPendingCompanyRequests(ctx, company.Keys, company)
	c.subscribeToParent(company)

	return nil
}

func (c *DataStreamClient) handlePartialCompanyMessage(ctx context.Context, resp *schematicdatastreamws.DataStreamResp) error {
	if resp.EntityID == nil || *resp.EntityID == "" {
		return fmt.Errorf("partial company message missing entity_id")
	}

	id := *resp.EntityID

	c.companyMu.Lock()
	existing, found := c.companyCache.primaryCache.Get(ctx, c.companyCache.idCacheKey(id))
	if !found || existing == nil {
		c.companyMu.Unlock()
		c.logger.Warn(ctx, fmt.Sprintf("Cache miss for partial company '%s', skipping", id))
		return nil
	}

	merged, err := PartialCompany(existing, resp.Data)
	if err != nil {
		c.companyMu.Unlock()
		return fmt.Errorf("failed to merge partial company: %v", err)
	}

	cacheResults, cacheErr := c.cacheCompanyForKeys(ctx, merged, false)
	c.companyMu.Unlock()

	if cacheErr != nil {
		return cacheErr
	}
	for cacheKey, err := range cacheResults {
		if err != nil {
			c.logger.Warn(ctx, fmt.Sprintf("Cache error for company key '%s': %v", cacheKey, err))
		}
	}
	c.notifyPendingCompanyRequests(ctx, merged.Keys, merged)
	c.subscribeToParent(merged)
	return nil
}

// subscribeToParent must not wait for the parent: the message worker calling it
// is the one that delivers it. getCompany's pending requests keep a burst of
// children from requesting the same parent twice.
func (c *DataStreamClient) subscribeToParent(company *rulesengine.Company) {
	if c.replicatorMode || company == nil || company.ParentID == nil || *company.ParentID == "" {
		return
	}

	parentID := *company.ParentID
	keys := companyIDKeys(parentID)
	if c.getCompanyFromCache(keys) != nil {
		return
	}

	go func() {
		ctx := context.Background()
		if _, err := c.getCompany(ctx, keys); err != nil {
			c.logger.Debug(ctx, fmt.Sprintf("Failed to subscribe to parent company '%s': %v", parentID, err))
		}
	}()
}

// withParentCredits pools a child's parent credits into a copy, so the cache
// keeps the child's own figures. In replicator mode the replicator fills the
// cache, so a parent it has not cached leaves the child with its own figures.
func (c *DataStreamClient) withParentCredits(ctx context.Context, company *rulesengine.Company) (*rulesengine.Company, error) {
	if company == nil || company.ParentID == nil || *company.ParentID == "" {
		return company, nil
	}

	parentID := *company.ParentID
	keys := companyIDKeys(parentID)
	parent := c.getCompanyFromCache(keys)
	if parent == nil {
		if c.replicatorMode {
			c.logger.Debug(ctx, fmt.Sprintf("Parent company '%s' is not cached; evaluating company '%s' with its own credits", parentID, company.ID))
			return company, nil
		}
		if !c.IsConnected() {
			return nil, fmt.Errorf("parent company %s is not cached and datastream is not connected", parentID)
		}

		var err error
		parent, err = c.getCompany(ctx, keys)
		if err != nil {
			return nil, fmt.Errorf("failed to get parent company %s: %w", parentID, err)
		}
	}
	if parent == nil || parent.ID != parentID {
		return nil, fmt.Errorf("parent company %s not found", parentID)
	}

	return MergeParentCredits(company, parent), nil
}

// Helper function to notify pending user requests
func (c *DataStreamClient) notifyPendingUserRequests(_ context.Context, keys map[string]string, user *rulesengine.User) {
	// Notify all goroutines waiting for this user
	c.pendingUserReqMu.Lock()
	defer c.pendingUserReqMu.Unlock()

	// For each relevant key, notify all waiting channels
	for key, value := range keys {
		cacheKey := c.resourceKeyToCacheKey(cacheKeyPrefixUser, key, value)
		if channels, ok := c.pendingUserRequests[cacheKey]; ok {
			for _, ch := range channels {
				// Non-blocking send - if the channel is full, we'll just continue
				select {
				case ch <- user:
				default:
				}
			}
			// Remove this set of channels as they've been notified
			delete(c.pendingUserRequests, cacheKey)
		}
	}
}

func (c *DataStreamClient) handleUserMessage(ctx context.Context, resp *schematicdatastreamws.DataStreamResp) error {
	if resp.MessageType == schematicdatastreamws.MessageTypePartial {
		return c.handlePartialUserMessage(ctx, resp)
	}

	var user *rulesengine.User
	err := json.Unmarshal(resp.Data, &user)
	if err != nil {
		return fmt.Errorf("failed to unmarshal user data: %v", err)
	}

	if user == nil {
		return nil
	}

	if resp.MessageType == schematicdatastreamws.MessageTypeDelete {
		c.userMu.Lock()
		c.userCache.deleteEntity(ctx, user, c.logger)
		c.userMu.Unlock()
		return nil
	}

	c.userMu.Lock()
	cacheResults := c.cacheUserForKeys(ctx, user)
	c.userMu.Unlock()

	// Check for cache errors and log warnings
	for cacheKey, cacheErr := range cacheResults {
		if cacheErr != nil {
			c.logger.Warn(ctx, fmt.Sprintf("Cache error for user key '%s': %v", cacheKey, cacheErr))
		}
	}

	// Notify pending requests with the user data
	c.notifyPendingUserRequests(ctx, user.Keys, user)

	return nil
}

func (c *DataStreamClient) handlePartialUserMessage(ctx context.Context, resp *schematicdatastreamws.DataStreamResp) error {
	if resp.EntityID == nil || *resp.EntityID == "" {
		return fmt.Errorf("partial user message missing entity_id")
	}

	id := *resp.EntityID

	c.userMu.Lock()
	existing, found := c.userCache.primaryCache.Get(ctx, c.userCache.idCacheKey(id))
	if !found || existing == nil {
		c.userMu.Unlock()
		c.logger.Warn(ctx, fmt.Sprintf("Cache miss for partial user '%s', skipping", id))
		return nil
	}

	merged, err := PartialUser(existing, resp.Data)
	if err != nil {
		c.userMu.Unlock()
		return fmt.Errorf("failed to merge partial user: %v", err)
	}

	cacheResults := c.cacheUserForKeys(ctx, merged)
	c.userMu.Unlock()

	for cacheKey, cacheErr := range cacheResults {
		if cacheErr != nil {
			c.logger.Warn(ctx, fmt.Sprintf("Cache error for user key '%s': %v", cacheKey, cacheErr))
		}
	}
	c.notifyPendingUserRequests(ctx, merged.Keys, merged)
	return nil
}

func (c *DataStreamClient) handleErrorMessage(ctx context.Context, resp *schematicdatastreamws.DataStreamResp) error {
	var respError schematicdatastreamws.DataStreamError
	err := json.Unmarshal(resp.Data, &respError)
	if err != nil {
		return fmt.Errorf("failed to unmarshal error message: %v", err)
	}

	// Check if we have both keys and entity type in the error response
	if len(respError.Keys) > 0 && respError.EntityType != nil {
		// Based on the entity type, notify the appropriate pending channels with nil
		switch *respError.EntityType {
		case schematicdatastreamws.EntityTypeCompany:
			c.notifyPendingCompanyRequests(ctx, respError.Keys, nil)
		case schematicdatastreamws.EntityTypeUser:
			c.notifyPendingUserRequests(ctx, respError.Keys, nil)
		default:
			// Unsupported entity type
			c.logger.Warn(ctx, fmt.Sprintf("Received error for unsupported entity type: %s", *respError.EntityType))
		}
	}

	return fmt.Errorf("%s", respError.Error)
}

// preflightCheckFlagOptions translates the API's preflight body into the rules
// engine's check options, so a flag evaluated locally answers the same
// hypothetical the REST path would.
func preflightCheckFlagOptions(preflight *schematicgo.PreflightRequestBody) []rulesengine.CheckFlagOption {
	if preflight == nil {
		return nil
	}

	opts := make([]rulesengine.CheckFlagOption, 0, 2+len(preflight.CreditCost))
	if preflight.Usage != nil {
		opts = append(opts, rulesengine.WithUsage(*preflight.Usage))
	}
	if preflight.EventUsage != nil {
		opts = append(opts, rulesengine.WithEventUsage(preflight.EventUsage.EventSubtype, preflight.EventUsage.Quantity))
	}
	for creditID, cost := range preflight.CreditCost {
		opts = append(opts, rulesengine.WithCreditCost(creditID, cost))
	}
	return opts
}

// ErrPreflightMultipleFlags is returned when a multi-flag check carries a
// preflight. A preflight asks whether one action would be allowed; applied to
// every flag in a set, the simulated quantity lands on every numeric condition
// and flips flags that have nothing to do with the action. The API answers a
// preflight on its multi-flag routes with a 400 for the same reason.
var ErrPreflightMultipleFlags = errors.New("preflight is only supported when checking a single flag")

// resolveEntities resolves the company and user an eval context names, with a
// child company's parent credits pooled in. This is the same work whatever
// flags are being checked, so CheckFlags does it once for a whole set rather
// than once per flag.
//
// A nil company or user is a valid answer: the eval context may name neither,
// and in replicator mode an uncached entity evaluates as absent rather than
// being fetched, since the external replicator owns populating the cache.
func (c *DataStreamClient) resolveEntities(
	ctx context.Context,
	evalCtx *schematicgo.CheckFlagRequestBody,
) (*rulesengine.Company, *rulesengine.User, error) {
	company, user, err := c.resolveOwnEntities(ctx, evalCtx)
	if err != nil {
		return nil, nil, err
	}

	company, err = c.withParentCredits(ctx, company)
	if err != nil {
		return nil, nil, err
	}

	return company, user, nil
}

func (c *DataStreamClient) resolveOwnEntities(
	ctx context.Context,
	evalCtx *schematicgo.CheckFlagRequestBody,
) (*rulesengine.Company, *rulesengine.User, error) {
	needsCompany := len(evalCtx.Company) > 0
	needsUser := len(evalCtx.User) > 0

	var cachedCompany *rulesengine.Company
	var cachedUser *rulesengine.User

	// Try to get cached data first
	if needsCompany {
		cachedCompany = c.getCompanyFromCache(evalCtx.Company)
	}
	if needsUser {
		cachedUser = c.getUserFromCache(evalCtx.User)
	}

	// If we have all cached data we need, use it
	if (!needsCompany || cachedCompany != nil) && (!needsUser || cachedUser != nil) {
		return cachedCompany, cachedUser, nil
	}

	// In replicator mode, evaluate with what the cache holds instead of
	// fetching: the external replicator owns populating it, and SchematicClient
	// only evaluates here once IsCacheReady says the replicator has finished.
	if c.replicatorMode {
		return cachedCompany, cachedUser, nil
	}

	// Otherwise, check if we're connected to datastream
	if !c.IsConnected() {
		return nil, nil, fmt.Errorf("datastream not connected")
	}

	// Fetch missing data from datastream
	var company *rulesengine.Company
	var user *rulesengine.User
	var err error

	if needsCompany {
		if cachedCompany != nil {
			company = cachedCompany
		} else {
			company, err = c.getCompany(ctx, evalCtx.Company)
			if err != nil {
				return nil, nil, fmt.Errorf("failed to get company data: %w", err)
			}
		}
	}

	if needsUser {
		if cachedUser != nil {
			user = cachedUser
		} else {
			user, err = c.getUser(ctx, evalCtx.User)
			if err != nil {
				return nil, nil, fmt.Errorf("failed to get user data: %w", err)
			}
		}
	}

	return company, user, nil
}

func (c *DataStreamClient) CheckFlag(ctx context.Context, evalCtx *schematicgo.CheckFlagRequestBody, flagKey string) (*rulesengine.CheckFlagResult, error) {
	// Get flag first - return error if not found
	flag, found := c.getFlag(ctx, flagKey)
	if !found {
		return nil, fmt.Errorf("flag not found: %s", flagKey)
	}

	company, user, err := c.resolveEntities(ctx, evalCtx)
	if err != nil {
		return nil, err
	}

	checkOpts := preflightCheckFlagOptions(evalCtx.Preflight)

	resp, err := c.evaluate(ctx, company, user, flag, checkOpts...)
	if err != nil {
		return nil, fmt.Errorf("rules engine error: %w", err)
	}

	return resp, nil
}

// CheckFlags evaluates many flags against one company and user in a single
// crossing into the rules engine, rather than one per flag.
//
// The company is what makes that worth doing: its traits, rules, entitlements
// and metrics are marshaled, copied into the engine's linear memory and parsed
// there, and checking N flags one at a time pays for all of it N times. Here
// the company and user are resolved once and cross once.
//
// Results come back in the order the keys were given. A key whose flag is not
// in the cache fails the whole call, so a caller cannot mistake a short result
// list for a set of negative verdicts; the SDK falls back to the API for the
// whole set.
//
// A preflight in the eval context is refused -- see ErrPreflightMultipleFlags.
func (c *DataStreamClient) CheckFlags(
	ctx context.Context,
	evalCtx *schematicgo.CheckFlagRequestBody,
	flagKeys []string,
) ([]*rulesengine.CheckFlagResult, error) {
	if evalCtx.Preflight != nil {
		return nil, ErrPreflightMultipleFlags
	}

	flags := make([]*rulesengine.Flag, 0, len(flagKeys))
	for _, flagKey := range flagKeys {
		flag, found := c.getFlag(ctx, flagKey)
		if !found {
			return nil, fmt.Errorf("flag not found: %s", flagKey)
		}
		flags = append(flags, flag)
	}

	company, user, err := c.resolveEntities(ctx, evalCtx)
	if err != nil {
		return nil, err
	}

	results, err := c.evaluateBulk(ctx, company, user, flags)
	if err != nil {
		return nil, fmt.Errorf("rules engine error: %w", err)
	}

	return results, nil
}

func (c *DataStreamClient) getAllFlags(ctx context.Context) error {
	// Check if there is already a pending request for flags
	c.pendingFlagReqMu.Lock()
	if c.pendingFlagRequest != nil {
		c.pendingFlagReqMu.Unlock()
		return nil
	}

	waitCh := make(chan bool, 1)
	c.pendingFlagRequest = waitCh
	c.pendingFlagReqMu.Unlock()
	defer func() {
		// Clear and close under the same lock the handlers send under, so a
		// flags reply that lands just after resourceTimeout cannot send into a
		// channel this waiter has already closed. That panic took down the one
		// message worker the pool runs, and every later flag update with it.
		c.pendingFlagReqMu.Lock()
		defer c.pendingFlagReqMu.Unlock()
		c.pendingFlagRequest = nil
		close(waitCh)
	}()

	req := &schematicdatastreamws.DataStreamReq{
		EntityType: schematicdatastreamws.EntityTypeFlags,
		PageSize:   schematicgo.Int(c.flagPageSize),
	}
	err := c.sendWebSocketMessage(ctx, req)
	if err != nil {
		c.logger.Error(ctx, fmt.Sprintf("Failed to send WebSocket message: %v", err))
		return err
	}

	select {
	case <-waitCh:
	case <-time.After(resourceTimeout):
		return fmt.Errorf("timeout while waiting for flags data")
	case <-ctx.Done():
		return ctx.Err()
	}
	return nil
}

func (c *DataStreamClient) getCompany(ctx context.Context, keys map[string]string) (*rulesengine.Company, error) {
	company := c.getCompanyFromCache(keys)
	if company != nil {
		return company, nil
	}

	waitCh := make(chan *rulesengine.Company, 1)
	cacheKeys := []string{}
	c.pendingCompReqMu.Lock()
	shouldSendRequest := true
	for key, value := range keys {
		cacheKey := c.resourceKeyToCacheKey(cacheKeyPrefixCompany, key, value)
		cacheKeys = append(cacheKeys, cacheKey)
		if existingChannels, ok := c.pendingCompanyRequests[cacheKey]; ok {
			c.pendingCompanyRequests[cacheKey] = append(existingChannels, waitCh)
			shouldSendRequest = false // Someone else already requested this
		} else {
			c.pendingCompanyRequests[cacheKey] = []chan *rulesengine.Company{waitCh}
		}
	}
	c.pendingCompReqMu.Unlock()

	if shouldSendRequest {
		req := &schematicdatastreamws.DataStreamReq{
			EntityType: schematicdatastreamws.EntityTypeCompany,
			Keys:       keys,
		}

		err := c.sendWebSocketMessage(ctx, req)
		if err != nil {
			c.cleanupPendingCompanyRequests(cacheKeys, waitCh)
			return nil, err
		}
	}

	var err error
	select {
	case company := <-waitCh:
		return company, nil
	case <-time.After(resourceTimeout):
		err = fmt.Errorf("timeout while waiting for company data")
	case <-ctx.Done():
		err = ctx.Err()
	}

	// Clean up all channels involved in this request
	c.cleanupPendingCompanyRequests(cacheKeys, waitCh)

	return nil, err
}

func (c *DataStreamClient) getUser(ctx context.Context, keys map[string]string) (*rulesengine.User, error) {
	user := c.getUserFromCache(keys)
	if user != nil {
		return user, nil
	}

	waitCh := make(chan *rulesengine.User, 1)
	cacheKeys := []string{}
	c.pendingUserReqMu.Lock()
	shouldSendRequest := true
	for key, value := range keys {
		cacheKey := c.resourceKeyToCacheKey(cacheKeyPrefixUser, key, value)
		cacheKeys = append(cacheKeys, cacheKey)
		if existingChannels, ok := c.pendingUserRequests[cacheKey]; ok {
			c.pendingUserRequests[cacheKey] = append(existingChannels, waitCh)
			shouldSendRequest = false // Someone else already requested this
		} else {
			c.pendingUserRequests[cacheKey] = []chan *rulesengine.User{waitCh}
		}
	}
	c.pendingUserReqMu.Unlock()

	if shouldSendRequest {
		req := &schematicdatastreamws.DataStreamReq{
			EntityType: schematicdatastreamws.EntityTypeUser,
			Keys:       keys,
		}

		err := c.sendWebSocketMessage(ctx, req)
		if err != nil {
			c.cleanupPendingUserRequests(cacheKeys, waitCh)
			return nil, err
		}
	}

	var err error
	select {
	case user := <-waitCh:
		return user, nil
	case <-time.After(resourceTimeout):
		err = fmt.Errorf("timeout while waiting for user data")
	case <-ctx.Done():
		err = ctx.Err()
	}

	// Clean up all channels involved in this request
	c.cleanupPendingUserRequests(cacheKeys, waitCh)

	return nil, err
}

func (c *DataStreamClient) getFlag(ctx context.Context, key string) (*rulesengine.Flag, bool) {
	c.flagsMu.RLock()
	defer c.flagsMu.RUnlock()
	flag, exists := c.flagsCacheProvider.Get(ctx, c.flagCacheKey(key))
	if !exists {
		return nil, false
	}
	return flag, true
}

// The seams below are the slice of this client the credit-lease flow drives.
// They are thin wrappers over the unexported paths a plain CheckFlag already
// takes, exported so the flow can live in its own package rather than reaching
// back into this one.

// GetFlag reads a flag from the local cache, reporting whether it was there.
func (c *DataStreamClient) GetFlag(ctx context.Context, key string) (*rulesengine.Flag, bool) {
	return c.getFlag(ctx, key)
}

// GetCompany resolves company keys to the cached company, falling back to a live
// fetch that waits for the entity to stream back. A child company comes back
// with its parent's spendable credits pooled in, and an error if the parent
// cannot be fetched.
func (c *DataStreamClient) GetCompany(ctx context.Context, keys map[string]string) (*rulesengine.Company, error) {
	company, err := c.getCompany(ctx, keys)
	if err != nil {
		return nil, err
	}
	return c.withParentCredits(ctx, company)
}

// GetCompanyWithoutParent resolves company keys the way GetCompany does but
// returns a child with its own credit figures, so it never waits on or fails
// with the child's parent.
func (c *DataStreamClient) GetCompanyWithoutParent(ctx context.Context, keys map[string]string) (*rulesengine.Company, error) {
	return c.getCompany(ctx, keys)
}

// GetUser resolves user keys the same way GetCompany resolves company keys.
func (c *DataStreamClient) GetUser(ctx context.Context, keys map[string]string) (*rulesengine.User, error) {
	return c.getUser(ctx, keys)
}

// EvaluateFlag runs the rules engine against already-resolved entities, either
// of which may be nil.
func (c *DataStreamClient) EvaluateFlag(
	ctx context.Context,
	flag *rulesengine.Flag,
	company *rulesengine.Company,
	user *rulesengine.User,
	opts ...rulesengine.CheckFlagOption,
) (*rulesengine.CheckFlagResult, error) {
	return c.evaluate(ctx, company, user, flag, opts...)
}

// evaluate runs one flag through the rules engine inside its own span.
//
// The evaluation is local, running in WebAssembly with no network involved, but
// it still needs its own span: a DataStream-served check that took milliseconds
// either waited on a Redis-backed cache or spent that time here, and nothing
// else on the span distinguishes the two.
func (c *DataStreamClient) evaluate(
	ctx context.Context,
	company *rulesengine.Company,
	user *rulesengine.User,
	flag *rulesengine.Flag,
	opts ...rulesengine.CheckFlagOption,
) (*rulesengine.CheckFlagResult, error) {
	ctx, span := c.tracers.For(ctx).Start(ctx, "Schematic.RulesEngine.CheckFlag", tracing.InternalSpanOptions...)
	defer span.End()

	if span.IsRecording() && flag != nil {
		span.SetAttributes(tracing.AttrFlagKey.String(flag.Key))
	}

	result, err := c.engine.CheckFlag(ctx, company, user, flag, opts...)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}
	if span.IsRecording() && result != nil {
		span.SetAttributes(
			tracing.AttrFlagValue.Bool(result.Value),
			tracing.AttrFlagReason.String(result.Reason),
		)
	}
	return result, nil
}

// evaluateBulk runs a set of flags through the rules engine in one call, inside
// a single span.
//
// One span for the set rather than one per flag: the whole point of the bulk
// call is that the flags are evaluated together, so per-flag spans would report
// the same interval several times over and multiply the cost of tracing a check
// by the number of flags in it.
func (c *DataStreamClient) evaluateBulk(
	ctx context.Context,
	company *rulesengine.Company,
	user *rulesengine.User,
	flags []*rulesengine.Flag,
) ([]*rulesengine.CheckFlagResult, error) {
	ctx, span := c.tracers.For(ctx).Start(ctx, "Schematic.RulesEngine.CheckFlags", tracing.InternalSpanOptions...)
	defer span.End()

	if span.IsRecording() {
		keys := make([]string, 0, len(flags))
		for _, flag := range flags {
			if flag != nil {
				keys = append(keys, flag.Key)
			}
		}
		span.SetAttributes(tracing.AttrFlagKeys.StringSlice(keys))
	}

	results, err := c.engine.CheckFlags(ctx, company, user, flags)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}
	return results, nil
}

// GetCachedCompany answers from the local cache alone, never over the wire. A
// child company comes back with its parent's credits pooled in only when the
// parent is cached too; otherwise it comes back with its own figures.
func (c *DataStreamClient) GetCachedCompany(keys map[string]string) *rulesengine.Company {
	company := c.getCompanyFromCache(keys)
	if company == nil || company.ParentID == nil || *company.ParentID == "" {
		return company
	}

	parent := c.getCompanyFromCache(companyIDKeys(*company.ParentID))
	if parent == nil {
		return company
	}
	return MergeParentCredits(company, parent)
}

// RedisClient is the Redis client this DataStream's caches share, or nil when
// they are local. Credit leases reuse it so an existing Redis setup backs lease
// state with no second client to wire up.
func (c *DataStreamClient) RedisClient() redis.UniversalClient {
	return c.redisClient
}

func (c *DataStreamClient) packageMessage(req *schematicdatastreamws.DataStreamReq) *schematicdatastreamws.DataStreamBaseReq {
	return &schematicdatastreamws.DataStreamBaseReq{
		Data: *req,
	}
}

func (c *DataStreamClient) getCompanyFromCache(keys map[string]string) *rulesengine.Company {
	c.companyMu.RLock()
	defer c.companyMu.RUnlock()
	ctx := context.Background()

	company, _ := c.companyCache.getFromCache(ctx, keys)
	return company
}

func (c *DataStreamClient) getUserFromCache(keys map[string]string) *rulesengine.User {
	c.userMu.RLock()
	defer c.userMu.RUnlock()
	ctx := context.Background()

	user, _ := c.userCache.getFromCache(ctx, keys)
	return user
}

// companyIDFromKeys mirrors the server, which resolves keys by company ID only
// when they are exactly {"id": "comp_..."}.
func companyIDFromKeys(keys map[string]string) (string, bool) {
	if len(keys) != 1 {
		return "", false
	}
	id, ok := keys[companyIDKey]
	if !ok || !strings.HasPrefix(id, companyIDPrefix) {
		return "", false
	}
	return id, true
}

func companyIDKeys(id string) map[string]string {
	return map[string]string{companyIDKey: id}
}

func (c *DataStreamClient) cacheVersion() string {
	versionKey := c.GetCacheVersion()
	if versionKey == "" {
		versionKey = c.engine.VersionKey()
	}
	return versionKey
}

func (c *DataStreamClient) flagCacheKey(key string) string {
	return fmt.Sprintf("%s:%s:%s:%s", cacheKeyPrefix, cacheKeyPrefixFlags, c.cacheVersion(), strings.ToLower(key))
}

// flagCacheScanPattern returns a Redis-style glob scoped to flag keys for the
// current cache version. Passed to CacheProvider.DeleteMissing so a full-flag
// sync only clears this cache's own slice of the keyspace and leaves sibling
// caches (companies, users, other versions) untouched.
func (c *DataStreamClient) flagCacheScanPattern() string {
	return fmt.Sprintf("%s:%s:%s:*", cacheKeyPrefix, cacheKeyPrefixFlags, c.cacheVersion())
}

// datastreamHandshakeHeaders returns the HTTP headers attached to the DataStream
// WebSocket handshake so the backend can distinguish direct-SDK connections
// from the schematic-datastream-replicator and correlate them to a release.
//
// The mode header is explicit rather than inferred from the client name so the
// backend can filter on it without parsing client identifiers.
func datastreamHandshakeHeaders() http.Header {
	h := http.Header{}
	h.Set("X-Schematic-Datastream-Mode", "direct")
	h.Set("X-Schematic-Client", schematicgo.SDKName)
	h.Set("X-Schematic-Client-Version", schematicgo.SDKVersion())
	return h
}

func (c *DataStreamClient) resourceKeyToCacheKey(resourceType string, key string, value string) string {
	return fmt.Sprintf("%s:%s:%s:%s:%s", cacheKeyPrefix, resourceType, c.cacheVersion(), strings.ToLower(key), strings.ToLower(value))
}

// Helper function to clean up pending company requests
func (c *DataStreamClient) cleanupPendingCompanyRequests(cacheKeys []string, waitCh chan *rulesengine.Company) {
	c.pendingCompReqMu.Lock()
	defer c.pendingCompReqMu.Unlock()
	for _, cacheKey := range cacheKeys {
		if channels, ok := c.pendingCompanyRequests[cacheKey]; ok {
			// Remove the specific channel from the list
			filteredChannels := []chan *rulesengine.Company{}
			for _, ch := range channels {
				if ch != waitCh {
					filteredChannels = append(filteredChannels, ch)
				}
			}
			if len(filteredChannels) > 0 {
				c.pendingCompanyRequests[cacheKey] = filteredChannels
			} else {
				delete(c.pendingCompanyRequests, cacheKey)
			}
		}
	}
	close(waitCh) // Close the wait channel to signal that we're done with it
}

func (c *DataStreamClient) cleanupPendingUserRequests(cacheKeys []string, waitCh chan *rulesengine.User) {
	c.pendingUserReqMu.Lock()
	defer c.pendingUserReqMu.Unlock()
	for _, cacheKey := range cacheKeys {
		if channels, ok := c.pendingUserRequests[cacheKey]; ok {
			// Remove the specific channel from the list
			filteredChannels := []chan *rulesengine.User{}
			for _, ch := range channels {
				if ch != waitCh {
					filteredChannels = append(filteredChannels, ch)
				}
			}
			if len(filteredChannels) > 0 {
				c.pendingUserRequests[cacheKey] = filteredChannels
			} else {
				delete(c.pendingUserRequests, cacheKey)
			}
		}
	}

	close(waitCh) // Close the wait channel to signal that we're done with it
}

func (c *DataStreamClient) cacheUserForKeys(ctx context.Context, user *rulesengine.User) map[string]error {
	if user == nil || len(user.Keys) == 0 {
		return nil
	}
	return c.userCache.cacheForKeys(ctx, user, c.cacheTTL, false)
}

func (c *DataStreamClient) cacheCompanyForKeys(ctx context.Context, company *rulesengine.Company, keepTTL bool) (map[string]error, error) {
	if company == nil {
		return nil, errors.New("company cannot be nil")
	}
	if company.ID == "" && len(company.Keys) == 0 {
		return nil, errors.New("no keys provided for company lookup")
	}
	return c.companyCache.cacheForKeys(ctx, company, c.cacheTTL, keepTTL), nil
}

func (c *DataStreamClient) UpdateCompanyMetrics(ctx context.Context, event *schematicgo.EventBodyTrack) error {
	if event == nil {
		return errors.New("event body cannot be nil")
	}

	keys := event.Company
	if len(keys) == 0 {
		return errors.New("no keys provided for company lookup")
	}

	quantity := int64(1)
	if event.Quantity != nil {
		quantity = *event.Quantity
	}
	if quantity == 0 {
		return nil
	}

	company := c.getCompanyFromCache(keys)
	if company == nil {
		return nil
	}

	// Create a deep copy of the company to avoid modifying the cached object directly
	companyCopy := DeepCopyCompany(company)

	// Update the metric value if it matches the event
	metricUpdated := false
	for _, metric := range companyCopy.Metrics {
		if metric == nil {
			continue
		}
		if metric.EventSubtype == event.Event {
			metric.Value += quantity
			metricUpdated = true
		}
	}
	if !metricUpdated {
		return nil
	}

	// In replicator mode the replicator owns these keys and their lifetime
	// (no expiry by default), so the bump keeps each key's current TTL rather
	// than applying the SDK's.
	c.companyMu.Lock()
	cacheResults, err := c.cacheCompanyForKeys(ctx, companyCopy, c.replicatorMode)
	c.companyMu.Unlock()

	if err != nil {
		return fmt.Errorf("failed to cache company metrics: %v", err)
	}

	// Log specific cache key failures
	for cacheKey, cacheErr := range cacheResults {
		if cacheErr != nil {
			c.logger.Warn(ctx, fmt.Sprintf("Failed to cache company metric for key '%s': %v", cacheKey, cacheErr))
		}
	}
	return nil
}

// startReplicatorHealthCheck starts a background goroutine that periodically checks
// the external replicator's readiness endpoint
func (c *DataStreamClient) startReplicatorHealthCheck() {
	ctx := context.Background()
	ticker := time.NewTicker(c.replicatorHealthCheck)
	defer ticker.Stop()

	c.logger.Info(ctx, fmt.Sprintf("Starting replicator health check with URL: %s, interval: %v", c.replicatorHealthURL, c.replicatorHealthCheck))

	// Initial health check
	c.checkReplicatorHealth(ctx)

	for {
		select {
		case <-c.replicatorHealthDone:
			c.logger.Info(ctx, "Replicator health check stopped")
			return
		case <-ticker.C:
			c.checkReplicatorHealth(ctx)
		}
	}
}

// checkReplicatorHealth performs a single health check against the external
// replicator.
//
// Readiness changes only on an explicit answer: a body that parses and carries
// a ready field, whatever the HTTP status (the replicator answers 503 with
// ready false while its cache loads). A poll that gets no such answer (a
// network error, a timeout, an unparseable body) keeps the readiness and cache
// version from the last answer. A missed poll says nothing about whether the
// cache is complete, and treating it as not ready would send every check in the
// process to the API over a replicator restart.
func (c *DataStreamClient) checkReplicatorHealth(ctx context.Context) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	resp, err := client.Get(c.replicatorHealthURL)
	if err != nil {
		c.logger.Debug(ctx, fmt.Sprintf("Replicator health check failed, keeping the last known readiness: %v", err))
		return
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.logger.Warn(ctx, fmt.Sprintf("Failed to read replicator health response, keeping the last known readiness: %v", err))
		return
	}

	var healthResp struct {
		Ready        *bool  `json:"ready"`
		CacheVersion string `json:"cache_version"`
	}
	if err := json.Unmarshal(body, &healthResp); err != nil || healthResp.Ready == nil {
		if err == nil {
			err = errors.New("no ready field")
		}
		c.logger.Warn(ctx, fmt.Sprintf("Failed to parse replicator health response (status %d), keeping the last known readiness: %v", resp.StatusCode, err))
		return
	}
	ready := *healthResp.Ready

	// Update replicator ready state and cache version
	wasReady := c.IsReplicatorReady()
	oldCacheVersion := c.GetCacheVersion()
	c.setReplicatorReady(ready, healthResp.CacheVersion)

	// Log state changes
	if ready && !wasReady {
		c.logger.Info(ctx, fmt.Sprintf("External replicator is now ready (cache_version: %s)", healthResp.CacheVersion))
	} else if !ready && wasReady {
		c.logger.Info(ctx, "External replicator is no longer ready")
	}

	// Log cache version changes
	if healthResp.CacheVersion != "" && healthResp.CacheVersion != oldCacheVersion {
		c.logger.Info(ctx, fmt.Sprintf("Replicator cache version changed: %s -> %s", oldCacheVersion, healthResp.CacheVersion))
	}
}

// IsReplicatorReady returns whether the external replicator is ready
func (c *DataStreamClient) IsReplicatorReady() bool {
	c.replicatorMu.RLock()
	defer c.replicatorMu.RUnlock()
	return c.replicatorReady
}

// setReplicatorReady updates the replicator ready state and cache version
func (c *DataStreamClient) setReplicatorReady(ready bool, cacheVersion string) {
	c.replicatorMu.Lock()
	defer c.replicatorMu.Unlock()
	c.replicatorReady = ready
	// Only update cache version if a non-empty value is provided, so an answer
	// without one keeps the version the cache keys are built from.
	if cacheVersion != "" {
		c.replicatorCacheVersion = cacheVersion
	}
}

// GetCacheVersion returns the cache version from the replicator (in replicator mode)
// or the local rulesengine version key (in direct WebSocket mode)
func (c *DataStreamClient) GetCacheVersion() string {
	if c.replicatorMode {
		c.replicatorMu.RLock()
		defer c.replicatorMu.RUnlock()
		return c.replicatorCacheVersion
	}
	return c.engine.VersionKey()
}

// IsReplicatorMode returns whether the client is running in replicator mode
func (c *DataStreamClient) IsReplicatorMode() bool {
	return c.replicatorMode
}
