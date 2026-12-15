package client

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestRetryAndReuse(t *testing.T) {
	var calls, conns atomic.Int32
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 || r.Method == "POST" {
			c, _, _ := w.(http.Hijacker).Hijack()
			c.Close()
			return
		}
		w.Write([]byte("ok"))
	}))
	s.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			conns.Add(1)
		}
	}
	s.Start()
	defer s.Close()
	c := NewClient(nil)
	defer c.Close()
	for range 2 {
		if b, _, e := c.Get(s.URL, nil); e != nil || string(b) != "ok" {
			t.Fatalf("read: %v", e)
		}
	}
	if calls.Load() != 3 || conns.Load() != 2 {
		t.Fatal("expected reconnect then reuse")
	}
	if _, _, e := c.Post(s.URL, "value=1", nil); e == nil || calls.Load() != 4 {
		t.Fatal("POST must not be replayed")
	}
}
func TestCancel(t *testing.T) {
	started := make(chan struct{})
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { close(started); <-r.Context().Done() }))
	defer s.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { _, _, err := NewClient(nil).WithContext(ctx).Get(s.URL, nil); done <- err }()
	<-started
	cancel()
	select {
	case e := <-done:
		if e == nil {
			t.Fatal("missing cancellation")
		}
	case <-time.After(time.Second):
		t.Fatal("slow cancellation")
	}
}
