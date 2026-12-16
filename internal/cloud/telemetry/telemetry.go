package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/abmarcum/multi-cloud-provider/internal/cloud/httpclient"
)

func isSafeOTLPEndpoint(rawURL string) bool {
	return httpclient.IsSafeOutboundURL(rawURL)
}

// TelemetryEvent models structured OpenTelemetry and audit logging events
type TelemetryEvent struct {
	Timestamp  string                 `json:"timestamp"`
	EventType  string                 `json:"event_type"` // "AUDIT", "COST", "RETRY", "POLICY", "PROVISION", "READ", "UPDATE", "DELETE"
	Provider   string                 `json:"provider"`
	Resource   string                 `json:"resource"`
	DurationMs int64                  `json:"duration_ms"`
	Metadata   map[string]interface{} `json:"metadata"`
}

const maxBufferedEvents = 512

var otlpHTTPClient = httpclient.NewHardened(2 * time.Second)

// DefaultExporter is the shared telemetry exporter used across cloud adapter lifecycles
var DefaultExporter = NewTelemetryExporter()

// TelemetryExporter outputs structured OpenTelemetry JSON logs and buffers events in a circular ring buffer
type TelemetryExporter struct {
	mu     sync.RWMutex
	events []TelemetryEvent
	head   int
	count  int
}

// NewTelemetryExporter returns a new TelemetryExporter instance
func NewTelemetryExporter() *TelemetryExporter {
	return &TelemetryExporter{
		events: make([]TelemetryEvent, maxBufferedEvents),
	}
}

// RecordEvent formats, buffers, and optionally exports a structured telemetry event to an OTLP HTTP collector
func (t *TelemetryExporter) RecordEvent(eventType string, provider string, resource string, duration time.Duration, meta map[string]interface{}) (string, error) {
	event := TelemetryEvent{
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		EventType:  eventType,
		Provider:   provider,
		Resource:   resource,
		DurationMs: duration.Milliseconds(),
		Metadata:   meta,
	}

	payload, err := json.Marshal(event)
	if err != nil {
		return "", err
	}

	t.mu.Lock()
	if len(t.events) == 0 {
		t.events = make([]TelemetryEvent, maxBufferedEvents)
	}
	if t.count < maxBufferedEvents {
		idx := (t.head + t.count) % maxBufferedEvents
		t.events[idx] = event
		t.count++
	} else {
		t.events[t.head] = event
		t.head = (t.head + 1) % maxBufferedEvents
	}
	t.mu.Unlock()

	if endpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"); endpoint != "" && os.Getenv("MULTICLOUD_MOCK_MODE") != "true" && isSafeOTLPEndpoint(endpoint) {
		/* #nosec G107 G704 */
		req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, endpoint, bytes.NewReader(payload))
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
			/* #nosec G107 G704 */
			if resp, err := otlpHTTPClient.Do(req); err == nil {
				httpclient.DrainAndClose(resp.Body)
			}
		}
	}

	return "[TelemetryExporter] " + string(payload), nil
}

// Events returns a chronological snapshot of recorded telemetry events
func (t *TelemetryExporter) Events() []TelemetryEvent {
	t.mu.RLock()
	defer t.mu.RUnlock()
	copied := make([]TelemetryEvent, t.count)
	for i := 0; i < t.count; i++ {
		copied[i] = t.events[(t.head+i)%maxBufferedEvents]
	}
	return copied
}
