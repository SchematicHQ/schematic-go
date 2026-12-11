package datastream_test

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"testing"
	"time"

	schematicdatastreamws "github.com/schematichq/schematic-datastream-ws"
	schematicgo "github.com/schematichq/schematic-go"
	"github.com/schematichq/schematic-go/cache"
	"github.com/schematichq/schematic-go/core"
	"github.com/schematichq/schematic-go/datastream"
	"github.com/schematichq/schematic-go/rulesengine"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	pooledChildID  = "comp_child"
	pooledCreditID = "credit-pooled"
	pooledFlagKey  = "pooled-credit-flag"
	pooledParentID = "comp_parent"
	pooledRate     = 5.0
)

var (
	pooledChildKeys  = map[string]string{"company_id": "child"}
	pooledParentKeys = map[string]string{"id": pooledParentID}
)

func pooledCompany(id string, keys map[string]string, parentID *string, balance float64) *rulesengine.Company {
	return &rulesengine.Company{
		ID:             id,
		AccountID:      "account_XXXX",
		EnvironmentID:  "env_XXXX",
		CreditBalances: map[string]float64{pooledCreditID: balance},
		Entitlements: []*rulesengine.FeatureEntitlement{{
			CreditID:        ptr(pooledCreditID),
			CreditRemaining: ptr(balance),
			FeatureID:       "feat_pooled",
			FeatureKey:      pooledFlagKey,
			ValueType:       rulesengine.EntitlementValueTypeCredit,
		}},
		Keys:     keys,
		ParentID: parentID,
	}
}

func pooledChild(balance float64) *rulesengine.Company {
	return pooledCompany(pooledChildID, pooledChildKeys, ptr(pooledParentID), balance)
}

func pooledParent(balance float64) *rulesengine.Company {
	return pooledCompany(pooledParentID, map[string]string{"company_id": "parent"}, nil, balance)
}

func fullCompanyMessage(company *rulesengine.Company) string {
	data, _ := json.Marshal(company)
	resp, _ := json.Marshal(schematicdatastreamws.DataStreamResp{
		EntityType:  string(schematicdatastreamws.EntityTypeCompany),
		Data:        data,
		MessageType: schematicdatastreamws.MessageTypeFull,
	})
	return string(resp)
}

func partialCompanyMessage(id string, fields map[string]any) string {
	data, _ := json.Marshal(fields)
	resp, _ := json.Marshal(schematicdatastreamws.DataStreamResp{
		EntityType:  string(schematicdatastreamws.EntityTypeCompany),
		EntityID:    &id,
		Data:        data,
		MessageType: schematicdatastreamws.MessageTypePartial,
	})
	return string(resp)
}

func pooledCreditFlag(t *testing.T) *rulesengine.Flag {
	t.Helper()
	var resp schematicdatastreamws.DataStreamResp
	require.NoError(t, json.Unmarshal([]byte(createMockCreditFlagData(pooledFlagKey, pooledCreditID, pooledRate)), &resp))
	var flag rulesengine.Flag
	require.NoError(t, json.Unmarshal(resp.Data, &flag))
	return &flag
}

type recordingCompanyCache struct {
	cache.CacheProvider[*rulesengine.Company]
	mu       sync.Mutex
	keysByID map[string]string
}

func (c *recordingCompanyCache) Set(ctx context.Context, key string, val *rulesengine.Company, ttl *time.Duration) error {
	if val != nil {
		c.mu.Lock()
		c.keysByID[val.ID] = key
		c.mu.Unlock()
	}
	return c.CacheProvider.Set(ctx, key, val, ttl)
}

func (c *recordingCompanyCache) stored(t *testing.T, id string) *rulesengine.Company {
	t.Helper()
	c.mu.Lock()
	key, ok := c.keysByID[id]
	c.mu.Unlock()
	require.True(t, ok)
	company, found := c.Get(context.Background(), key)
	require.True(t, found)
	return company
}

type parentHarness struct {
	cache    *recordingCompanyCache
	client   *datastream.DataStreamClient
	outgoing chan string
	requests chan map[string]string
}

func newParentHarness(t *testing.T, answer func(keys map[string]string) *rulesengine.Company) *parentHarness {
	t.Helper()
	server, incoming, outgoing := setupMockWebSocketServer()
	t.Cleanup(server.Close)
	t.Cleanup(func() { close(outgoing) })

	h := &parentHarness{
		cache: &recordingCompanyCache{
			CacheProvider: cache.NewLocalCache[*rulesengine.Company](100, time.Minute),
			keysByID:      map[string]string{},
		},
		outgoing: outgoing,
		requests: make(chan map[string]string, 100),
	}

	options := createTestClientOptions(server.URL, NewMockLogger(), "test-api-key")
	options.CompanyCache = h.cache
	h.client = datastream.NewDataStreamClient(options, &core.DatastreamOptions{CacheTTL: 5 * time.Minute})
	h.client.Start()
	t.Cleanup(h.client.Close)

	go func() {
		for msg := range incoming {
			var req schematicdatastreamws.DataStreamBaseReq
			if json.Unmarshal([]byte(msg), &req) != nil || req.Data.EntityType != schematicdatastreamws.EntityTypeCompany {
				continue
			}
			h.requests <- req.Data.Keys
			if answer == nil {
				continue
			}
			if company := answer(req.Data.Keys); company != nil {
				outgoing <- fullCompanyMessage(company)
			}
		}
	}()

	require.Eventually(t, h.client.IsConnected, 2*time.Second, 10*time.Millisecond)
	outgoing <- createMockCreditFlagData(pooledFlagKey, pooledCreditID, pooledRate)
	require.Eventually(t, func() bool {
		_, ok := h.client.GetFlag(context.Background(), pooledFlagKey)
		return ok
	}, 2*time.Second, 10*time.Millisecond)

	return h
}

func (h *parentHarness) awaitRequest(t *testing.T, keys map[string]string) {
	t.Helper()
	timeout := time.After(2 * time.Second)
	for {
		select {
		case got := <-h.requests:
			if assert.ObjectsAreEqual(keys, got) {
				return
			}
		case <-timeout:
			t.Fatalf("no company request with keys %v", keys)
		}
	}
}

func (h *parentHarness) awaitCached(t *testing.T, keys map[string]string) {
	t.Helper()
	require.Eventually(t, func() bool { return h.client.GetCachedCompany(keys) != nil }, 2*time.Second, 10*time.Millisecond)
}

func (h *parentHarness) check(t *testing.T) bool {
	t.Helper()
	result, err := h.client.CheckFlag(context.Background(), &schematicgo.CheckFlagRequestBody{Company: pooledChildKeys}, pooledFlagKey)
	require.NoError(t, err)
	return result.Value
}

func (h *parentHarness) pushChildAndParent(t *testing.T, childBalance, parentBalance float64) {
	t.Helper()
	h.outgoing <- fullCompanyMessage(pooledChild(childBalance))
	h.awaitRequest(t, pooledParentKeys)
	h.outgoing <- fullCompanyMessage(pooledParent(parentBalance))
	h.awaitCached(t, pooledParentKeys)
}

func TestChildCompanySubscribesToParentByID(t *testing.T) {
	h := newParentHarness(t, nil)

	h.outgoing <- fullCompanyMessage(pooledChild(2))

	h.awaitRequest(t, pooledParentKeys)
}

func TestCheckFlagPoolsParentCreditsOnceTheParentArrives(t *testing.T) {
	h := newParentHarness(t, nil)
	h.outgoing <- fullCompanyMessage(pooledChild(2))
	h.awaitRequest(t, pooledParentKeys)
	h.awaitCached(t, pooledChildKeys)

	own, err := h.client.EvaluateFlag(context.Background(), pooledCreditFlag(t), h.client.GetCachedCompany(pooledChildKeys), nil)
	require.NoError(t, err)
	assert.False(t, own.Value)

	h.outgoing <- fullCompanyMessage(pooledParent(100))
	h.awaitCached(t, pooledParentKeys)

	assert.True(t, h.check(t))
}

func TestCheckFlagPoolsAParentHoldingOnlyPacks(t *testing.T) {
	h := newParentHarness(t, nil)
	parent := pooledParent(100)
	parent.Subscription = &rulesengine.Subscription{
		ID:          "sub_parent",
		PeriodStart: time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC),
		PeriodEnd:   time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC),
	}
	require.True(t, parent.BasePlanID == nil && len(parent.PlanIDs) == 0)

	h.outgoing <- fullCompanyMessage(pooledChild(2))
	h.awaitRequest(t, pooledParentKeys)
	h.outgoing <- fullCompanyMessage(parent)
	h.awaitCached(t, pooledParentKeys)

	assert.True(t, h.check(t))
}

func TestCheckFlagOverdraftsOnTheParentsPostpaidPolicy(t *testing.T) {
	tests := []struct {
		name          string
		parentBalance float64
		want          bool
	}{
		{name: "parent debt within its limit", parentBalance: -30, want: true},
		{name: "parent debt at its limit", parentBalance: -100, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newParentHarness(t, nil)
			parent := pooledParent(tt.parentBalance)
			parent.CreditPostpaid = rulesengine.CreditPostpaidMap{pooledCreditID: {OverdraftLimit: new(100.0)}}

			h.outgoing <- fullCompanyMessage(pooledChild(2))
			h.awaitRequest(t, pooledParentKeys)
			h.outgoing <- fullCompanyMessage(parent)
			h.awaitCached(t, pooledParentKeys)

			assert.Equal(t, tt.want, h.check(t))
		})
	}
}

func TestCheckFlagFailsWhenTheParentCannotBeFetched(t *testing.T) {
	h := newParentHarness(t, nil)
	h.outgoing <- fullCompanyMessage(pooledChild(2))
	h.awaitCached(t, pooledChildKeys)

	_, err := h.client.CheckFlag(context.Background(), &schematicgo.CheckFlagRequestBody{Company: pooledChildKeys}, pooledFlagKey)

	assert.ErrorContains(t, err, pooledParentID)
}

func TestParentCreditPartialChangesTheChildsNextEvaluation(t *testing.T) {
	h := newParentHarness(t, nil)
	h.pushChildAndParent(t, 2, 100)
	require.True(t, h.check(t))

	h.outgoing <- partialCompanyMessage(pooledParentID, map[string]any{
		"credit_balances": map[string]float64{pooledCreditID: 1},
	})

	require.Eventually(t, func() bool {
		result, err := h.client.CheckFlag(context.Background(), &schematicgo.CheckFlagRequestBody{Company: pooledChildKeys}, pooledFlagKey)
		return err == nil && !result.Value
	}, 2*time.Second, 10*time.Millisecond)
	company, err := h.client.GetCompany(context.Background(), pooledChildKeys)
	require.NoError(t, err)
	assert.Equal(t, 3.0, company.CreditBalances[pooledCreditID])
}

func TestFullChildMessageMovingToAnotherParentPoolsTheNewParent(t *testing.T) {
	const otherParentID = "comp_parent_2"
	otherParentKeys := map[string]string{"id": otherParentID}
	h := newParentHarness(t, nil)
	h.pushChildAndParent(t, 2, 100)
	require.True(t, h.check(t))

	h.outgoing <- fullCompanyMessage(pooledCompany(pooledChildID, pooledChildKeys, new(otherParentID), 2))
	h.awaitRequest(t, otherParentKeys)
	h.outgoing <- fullCompanyMessage(pooledCompany(otherParentID, map[string]string{"company_id": "parent-2"}, nil, 1))
	h.awaitCached(t, otherParentKeys)

	assert.False(t, h.check(t))
	company, err := h.client.GetCompany(context.Background(), pooledChildKeys)
	require.NoError(t, err)
	assert.Equal(t, 3.0, company.CreditBalances[pooledCreditID])
	assert.Equal(t, 3.0, *company.Entitlements[0].CreditRemaining)
}

func TestFullChildMessageDroppingItsParentEvaluatesOwnCredits(t *testing.T) {
	h := newParentHarness(t, nil)
	h.pushChildAndParent(t, 2, 100)
	require.True(t, h.check(t))

	h.outgoing <- fullCompanyMessage(pooledCompany(pooledChildID, pooledChildKeys, nil, 2))

	require.Eventually(t, func() bool {
		cached := h.client.GetCachedCompany(pooledChildKeys)
		return cached != nil && cached.CreditBalances[pooledCreditID] == 2
	}, 2*time.Second, 10*time.Millisecond)
	assert.False(t, h.check(t))
	company, err := h.client.GetCompany(context.Background(), pooledChildKeys)
	require.NoError(t, err)
	assert.Nil(t, company.ParentID)
	assert.Equal(t, 2.0, company.CreditBalances[pooledCreditID])
	assert.Equal(t, 2.0, *company.Entitlements[0].CreditRemaining)
}

func TestCachedChildKeepsItsOwnCreditsAfterAMergedEvaluation(t *testing.T) {
	h := newParentHarness(t, nil)
	h.pushChildAndParent(t, 2, 100)

	require.True(t, h.check(t))

	merged, err := h.client.GetCompany(context.Background(), pooledChildKeys)
	require.NoError(t, err)
	assert.Equal(t, 102.0, merged.CreditBalances[pooledCreditID])
	assert.Equal(t, 102.0, *merged.Entitlements[0].CreditRemaining)

	stored := h.cache.stored(t, pooledChildID)
	assert.Equal(t, 2.0, stored.CreditBalances[pooledCreditID])
	assert.Equal(t, 2.0, *stored.Entitlements[0].CreditRemaining)
}

func newPooledReplicatorClient(t *testing.T, companies ...*rulesengine.Company) *datastream.DataStreamClient {
	t.Helper()
	const version = "v1"
	ctx := context.Background()
	health := startHealthServer(t, http.StatusOK, true, version)

	companyCache := cache.NewLocalCache[*rulesengine.Company](100, time.Minute)
	flags := cache.NewLocalCache[*rulesengine.Flag](100, time.Minute)
	for _, company := range companies {
		require.NoError(t, companyCache.Set(ctx, "schematic:company:"+version+":"+company.ID, company, nil))
	}
	require.NoError(t, flags.Set(ctx, "schematic:flags:"+version+":"+pooledFlagKey, pooledCreditFlag(t), nil))

	options := createTestClientOptions("", NewMockLogger(), "test-api-key")
	options.CompanyCache = companyCache
	options.FlagCache = flags
	client := datastream.NewDataStreamClient(options, &core.DatastreamOptions{
		CacheTTL:              5 * time.Minute,
		ReplicatorMode:        true,
		ReplicatorHealthURL:   health.url,
		ReplicatorHealthCheck: 10 * time.Millisecond,
	})
	client.Start()
	t.Cleanup(client.Close)
	require.Eventually(t, client.IsCacheReady, 2*time.Second, 5*time.Millisecond)
	return client
}

func TestReplicatorModeMergesACachedParent(t *testing.T) {
	client := newPooledReplicatorClient(t, pooledChild(2), pooledParent(100))
	ctx := context.Background()
	childKeys := map[string]string{"id": pooledChildID}

	result, err := client.CheckFlag(ctx, &schematicgo.CheckFlagRequestBody{Company: childKeys}, pooledFlagKey)
	require.NoError(t, err)
	assert.True(t, result.Value)

	assert.Equal(t, 102.0, client.GetCachedCompany(childKeys).CreditBalances[pooledCreditID])
	company, err := client.GetCompany(ctx, childKeys)
	require.NoError(t, err)
	assert.Equal(t, 102.0, company.CreditBalances[pooledCreditID])
}

func TestReplicatorModeKeepsOwnCreditsWithoutACachedParent(t *testing.T) {
	client := newPooledReplicatorClient(t, pooledChild(2))
	ctx := context.Background()
	childKeys := map[string]string{"id": pooledChildID}

	result, err := client.CheckFlag(ctx, &schematicgo.CheckFlagRequestBody{Company: childKeys}, pooledFlagKey)
	require.NoError(t, err)
	assert.False(t, result.Value)

	assert.Equal(t, 2.0, client.GetCachedCompany(childKeys).CreditBalances[pooledCreditID])
}

func TestCompanyWithoutEntityKeysIsCachedByID(t *testing.T) {
	const id = "comp_keyless"
	keys := map[string]string{"id": id}
	h := newParentHarness(t, func(requested map[string]string) *rulesengine.Company {
		if requested["id"] != id {
			return nil
		}
		return &rulesengine.Company{ID: id, AccountID: "account_XXXX", EnvironmentID: "env_XXXX"}
	})

	company, err := h.client.GetCompany(context.Background(), keys)
	require.NoError(t, err)
	require.NotNil(t, company)
	assert.Equal(t, id, company.ID)

	cached := h.client.GetCachedCompany(keys)
	require.NotNil(t, cached)
	assert.Equal(t, id, cached.ID)
}
