package mcpserver

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"
)

// sseWriter injects SSE comment lines into an event stream that would
// otherwise sit silent. A comment is a complete event, written only between
// the handler's own writes, so it cannot split a JSON-RPC event.
type sseWriter struct {
	http.ResponseWriter
	ctx context.Context

	mu     sync.Mutex
	done   bool
	stream bool // response is text/event-stream
	stopc  chan struct{}
}

func startSSEKeepAlive(w http.ResponseWriter, ctx context.Context) *sseWriter {
	k := &sseWriter{ResponseWriter: w, ctx: ctx, stopc: make(chan struct{})}
	if sseKeepAlive > 0 {
		go k.loop(sseKeepAlive)
	}
	return k
}

func (k *sseWriter) stop() {
	k.mu.Lock()
	k.done = true
	k.mu.Unlock()
	close(k.stopc)
}

func (k *sseWriter) WriteHeader(code int) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.ResponseWriter.WriteHeader(code)
}

func (k *sseWriter) Write(p []byte) (int, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if isEventStream(k.Header().Get("Content-Type")) {
		k.stream = true
	}
	return k.ResponseWriter.Write(p)
}

func (k *sseWriter) Flush() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.flushLocked()
}

func (k *sseWriter) flushLocked() {
	if f, ok := k.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (k *sseWriter) loop(interval time.Duration) {
	timer := time.NewTimer(interval)
	defer timer.Stop()
	for {
		select {
		case <-k.stopc:
			return
		case <-k.ctx.Done():
			return
		case <-timer.C:
		}
		k.mu.Lock()
		done, stream := k.done, k.stream
		if done || !stream {
			k.mu.Unlock()
			if done {
				return
			}
			timer.Reset(interval)
			continue
		}
		_, err := k.ResponseWriter.Write([]byte(": keepalive\n\n"))
		if err == nil {
			k.flushLocked()
		}
		k.mu.Unlock()
		if err != nil {
			return
		}
		timer.Reset(interval)
	}
}

func isEventStream(contentType string) bool {
	base, _, _ := strings.Cut(contentType, ";")
	return strings.EqualFold(strings.TrimSpace(base), "text/event-stream")
}
