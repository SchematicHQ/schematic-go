package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	schematicgo "github.com/schematichq/schematic-go"
	option "github.com/schematichq/schematic-go/option"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type eventCaptureServer struct {
	*httptest.Server

	mu       sync.Mutex
	received int
}

func newEventCaptureServer(t *testing.T, beforeAccept func()) *eventCaptureServer {
	t.Helper()
	s := &eventCaptureServer{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Events []json.RawMessage `json:"events"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		beforeAccept()
		s.mu.Lock()
		s.received += len(payload.Events)
		s.mu.Unlock()
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *eventCaptureServer) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.received
}

func newEventCaptureClient(url string) *SchematicClient {
	return NewSchematicClient(
		option.WithAPIKey("test-api-key"),
		option.WithEventCaptureBaseURL(url),
		option.WithEventBufferPeriod(time.Hour),
	)
}

func trackEvent(client *SchematicClient) {
	client.Track(context.Background(), &schematicgo.EventBodyTrack{
		Event:   "api-calls",
		Company: map[string]string{"id": "company_1"},
	})
}

func TestCloseReturnsOnlyOnceBufferedEventsAreSent(t *testing.T) {
	server := newEventCaptureServer(t, func() { time.Sleep(200 * time.Millisecond) })
	client := newEventCaptureClient(server.URL)

	trackEvent(client)
	client.Close()

	assert.Equal(t, 1, server.count())
}

func TestCloseSendsEventsStillQueuedForTheWorker(t *testing.T) {
	firstBatch := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	server := newEventCaptureServer(t, func() {
		once.Do(func() {
			close(firstBatch)
			<-release
		})
	})
	client := newEventCaptureClient(server.URL)

	for range 130 {
		trackEvent(client)
	}
	<-firstBatch

	closed := make(chan struct{})
	go func() {
		client.Close()
		close(closed)
	}()
	require.Eventually(t, func() bool {
		select {
		case <-client.stopWorker:
			return true
		default:
			return false
		}
	}, 2*time.Second, 5*time.Millisecond)
	close(release)

	select {
	case <-closed:
	case <-time.After(15 * time.Second):
		t.Fatal("Close never returned")
	}
	assert.Equal(t, 130, server.count())
}
