package llm

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/edynasty/RepoWiki/internal/observe"
)

func TestResponseBodyBoundary(t *testing.T) {
	valid := "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"ok\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n"
	for _, encoding := range []string{"identity", "gzip-inflated", "gzip-wire"} {
		t.Run(encoding, func(t *testing.T) {
			var payload bytes.Buffer
			wireEncoding := "identity"
			if encoding != "identity" {
				wireEncoding = "gzip"
				level := gzip.BestSpeed
				if encoding == "gzip-wire" {
					level = gzip.NoCompression
				}
				gz, err := gzip.NewWriterLevel(&payload, level)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := fmt.Fprint(gz, valid, strings.Repeat(" ", maxResponseBytes)); err != nil {
					t.Fatal(err)
				}
				if err := gz.Close(); err != nil {
					t.Fatal(err)
				}
			} else {
				payload.WriteString(valid)
				payload.WriteString(strings.Repeat(" ", maxResponseBytes))
			}
			var hits atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				hits.Add(1)
				w.Header().Set("Content-Type", "text/event-stream")
				w.Header().Set("Content-Encoding", wireEncoding)
				w.Write(payload.Bytes())
			}))
			defer srv.Close()
			c := NewClient(Config{BaseURL: srv.URL, Model: "fixture", MaxAttempts: 2}, NewMeter(Budget{}))
			_, err := c.Complete(context.Background(), Request{Messages: []Message{{Role: "user", Content: "fixture"}}})
			var pe *ProtocolError
			if !errors.As(err, &pe) || pe.Code != "response_too_large" || hits.Load() != 1 {
				t.Fatalf("got %v after %d hits; want response_too_large once", err, hits.Load())
			}
		})
	}
}

func TestSSEAfterHTTPStatusDoesNotRetryOrDoubleSettle(t *testing.T) {
	for _, mode := range []string{"cancel", "timeout", "disconnect", "503"} {
		t.Run(mode, func(t *testing.T) {
			var hits, settlements atomic.Int32
			started := make(chan struct{})
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				n := hits.Add(1)
				if mode == "503" && n == 1 {
					w.WriteHeader(http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "text/event-stream")
				if mode == "503" {
					fmt.Fprint(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"ok\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
					return
				}
				if mode == "disconnect" {
					w.Header().Set("Content-Length", "5000")
				}
				fmt.Fprint(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"partial\"}}]}\n\n")
				w.(http.Flusher).Flush()
				if n == 1 {
					close(started)
				}
				if mode != "disconnect" {
					<-r.Context().Done()
				}
			}))
			defer srv.Close()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if mode == "cancel" {
				go func() {
					select {
					case <-started:
						cancel()
					case <-ctx.Done():
					}
				}()
			}
			c := NewClient(Config{BaseURL: srv.URL, Model: "fixture", Timeout: 400 * time.Millisecond, MaxAttempts: 2, MaxBackoff: time.Millisecond}, NewMeter(Budget{}))
			resp, err := c.Complete(WithAttemptSettled(ctx, func() { settlements.Add(1) }), Request{Messages: []Message{{Role: "user", Content: "fixture"}}})
			if mode == "503" {
				if err != nil || resp.Message.Content != "ok" || hits.Load() != 2 || settlements.Load() != 2 {
					t.Fatalf("retry control: %v, hits=%d settlements=%d", err, hits.Load(), settlements.Load())
				}
				return
			}
			var pe *ProtocolError
			if mode == "cancel" && !errors.Is(err, context.Canceled) || mode != "cancel" && (!errors.As(err, &pe) || pe.Code != "incomplete_response") || hits.Load() != 1 || settlements.Load() != 1 {
				t.Fatalf("got %v after %d hits/%d settlements", err, hits.Load(), settlements.Load())
			}
		})
	}
}

func TestResponsesCacheDiagnosticSources(t *testing.T) {
	bus := observe.NewBus(observe.BusDefaults{})
	defer bus.Close()
	events := make(chan observe.Event, 1)
	bus.Subscribe(observe.SinkFunc(func(e observe.Event) {
		if e.Type == observe.EventCacheObserved {
			events <- e
		}
	}))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"status":"completed","output_text":"ok","usage":{"input_tokens":100,"output_tokens":5,"total_tokens":105,"input_tokens_details":{"cached_tokens":30},"prompt_cache_hit_tokens":30,"prompt_cache_miss_tokens":70,"cached_tokens":0,"cache_read_input_tokens":0}}`)
	}))
	defer srv.Close()
	c := NewClient(Config{Protocol: ProtocolOpenAIResponses, BaseURL: srv.URL, Model: "fixture", Observer: bus, MaxAttempts: 1}, NewMeter(Budget{}))
	resp, err := c.Complete(context.Background(), Request{Messages: []Message{{Role: "user", Content: "fixture"}}})
	if err != nil || resp.Usage.CacheMeasured || resp.Usage.CachedTokens != 0 || !resp.Usage.CacheAnomaly {
		t.Fatalf("conflicting Responses JSON usage: %+v, %v", resp, err)
	}
	select {
	case ev := <-events:
		fields := map[string]observe.CacheField{}
		for _, f := range ev.Cache.Fields {
			fields[f.Name] = f
		}
		if len(fields) != 5 || fields["input_tokens_details.cached_tokens"].Tokens != 30 || fields["prompt_cache_miss_tokens"].Tokens != 70 || fields["cached_tokens"].CompatibilityZero || fields["cache_read_input_tokens"].CompatibilityZero || !ev.Cache.Anomaly {
			t.Fatalf("lost cache field provenance: %+v", ev.Cache)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("cache event was not delivered")
	}
}
