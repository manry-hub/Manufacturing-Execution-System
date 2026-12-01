package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"mes/edge-go/internal/model"
)

// Bridge forwards processed telemetry events asynchronously to NestJS TelemetryGateway.
type Bridge struct {
	url        string
	secret     string
	client     *http.Client
	ch         chan model.BroadcastPayload
	dropped    atomic.Int64
	delivered  atomic.Int64
	cancelOnce sync.Once
	cancel     context.CancelFunc
	wg         sync.WaitGroup
}

// NewBridge creates a bounded non-blocking bridge to NestJS.
func NewBridge(url, secret string, bufferSize int) *Bridge {
	if bufferSize <= 0 {
		bufferSize = 1024
	}
	return &Bridge{
		url:    url,
		secret: secret,
		client: &http.Client{Timeout: 3 * time.Second},
		ch:     make(chan model.BroadcastPayload, bufferSize),
	}
}

// Start launches the background worker goroutine until ctx is cancelled.
func (b *Bridge) Start(ctx context.Context) {
	workerCtx, cancel := context.WithCancel(ctx)
	b.cancel = cancel
	b.wg.Add(1)
	go func() {
		defer b.wg.Done()
		for {
			select {
			case <-workerCtx.Done():
				return
			case payload := <-b.ch:
				b.send(workerCtx, payload)
			}
		}
	}()
}

// Stop cancels the worker and waits for clean exit.
func (b *Bridge) Stop() {
	b.cancelOnce.Do(func() {
		if b.cancel != nil {
			b.cancel()
		}
	})
	b.wg.Wait()
}

// Enqueue submits a broadcast event without blocking the ingestion hot path.
func (b *Bridge) Enqueue(payload model.BroadcastPayload) {
	if b.url == "" {
		return
	}
	select {
	case b.ch <- payload:
	default:
		b.dropped.Add(1)
	}
}

// Stats returns delivered and dropped counters.
func (b *Bridge) Stats() (delivered, dropped int64) {
	return b.delivered.Load(), b.dropped.Load()
}

func (b *Bridge) send(ctx context.Context, payload model.BroadcastPayload) {
	body, err := json.Marshal(payload)
	if err != nil {
		log.Printf("[telemetry-bridge] marshal error: %v", err)
		return
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.url, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	if b.secret != "" {
		req.Header.Set("X-Internal-Bridge-Secret", b.secret)
	}

	resp, err := b.client.Do(req)
	if err != nil {
		b.dropped.Add(1)
		return
	}
	_ = resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		b.delivered.Add(1)
	} else {
		b.dropped.Add(1)
	}
}
