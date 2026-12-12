package mcpserver

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/stefiix92/coachd/internal/auth"
	"github.com/stefiix92/coachd/internal/civil"
)

// A live MCP session holds an SSE response open (subscriptions/listen on
// 2026-07-28, and any tool call that is still running). The HTTP server's
// write deadline is absolute, and a proxy drops a stream that sends no
// bytes. The session must still be fed a keepalive after that deadline.
func TestLiveSessionKeepalivePastWriteDeadline(t *testing.T) {
	prev := sseKeepAlive
	sseKeepAlive = 300 * time.Millisecond
	t.Cleanup(func() { sseKeepAlive = prev })

	e := newEnv(t, readIdentity())
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	const writeDeadline = 150 * time.Millisecond
	h := Handler(New(Deps{
		DB: e.db, Sync: e.sync, TZ: testTZ, Now: func() time.Time { return testNow },
		KeyExpires: fixedDate(civil.Of(testNow, testTZ).AddDays(30)), DataDir: e.dir, Audit: e.audit,
	}, "test"))
	id := *readIdentity()
	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r = r.WithContext(auth.WithIdentity(r.Context(), id))
			h.ServeHTTP(w, r)
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       writeDeadline,
		WriteTimeout:      writeDeadline,
	}
	go srv.Serve(ln)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	})

	cap := &bodyCapture{}
	c := mcp.NewClient(&mcp.Implementation{Name: "hold", Version: "1"}, &mcp.ClientOptions{
		ToolListChangedHandler: func(context.Context, *mcp.ToolListChangedRequest) {},
	})
	cs, err := c.Connect(context.Background(), &mcp.StreamableClientTransport{
		Endpoint: "http://" + ln.Addr().String(),
		HTTPClient: &http.Client{Transport: &captureTransport{
			base: http.DefaultTransport, cap: cap,
		}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	if cs.InitializeResult().ProtocolVersion != "2026-07-28" {
		t.Fatalf("protocol %s", cs.InitializeResult().ProtocolVersion)
	}
	if caps := cs.InitializeResult().Capabilities; caps == nil || caps.Tools == nil || !caps.Tools.ListChanged {
		t.Fatalf("tools capability %+v, want listChanged so the client holds a stream", caps)
	}

	deadline := time.Now().Add(2 * time.Second)
	for !bytes.Contains(cap.snapshot(), []byte(": keepalive")) {
		if time.Now().After(deadline) {
			t.Fatalf("no SSE keepalive after the write deadline; body %q", cap.snapshot())
		}
		time.Sleep(20 * time.Millisecond)
	}
	if _, err := cs.ListTools(context.Background(), nil); err != nil {
		t.Fatalf("session died after keepalive: %v", err)
	}
}

type bodyCapture struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (c *bodyCapture) snapshot() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]byte(nil), c.b.Bytes()...)
}

func (c *bodyCapture) add(p []byte) {
	c.mu.Lock()
	c.b.Write(p)
	c.mu.Unlock()
}

type captureTransport struct {
	base http.RoundTripper
	cap  *bodyCapture
}

func (t *captureTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(r)
	if err != nil || resp == nil || resp.Body == nil {
		return resp, err
	}
	resp.Body = &captureBody{ReadCloser: resp.Body, cap: t.cap}
	return resp, nil
}

type captureBody struct {
	io.ReadCloser
	cap *bodyCapture
}

func (b *captureBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if n > 0 {
		b.cap.add(p[:n])
	}
	return n, err
}
