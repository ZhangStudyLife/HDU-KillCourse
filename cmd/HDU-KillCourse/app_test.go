package main

import (
	"context"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/cr4n5/HDU-KillCourse/config"
)

func TestLocalAPI(t *testing.T) {
	cfg := &config.Config{}
	cfg.CasLogin.Password = "secret"
	cfg.SmtpEmail.Password = "secret"
	a := app{cfg: cfg}
	h := a.handler("127.0.0.1:4567", "abc")
	for _, tc := range []struct {
		host, origin, key string
		code              int
	}{
		{"127.0.0.1:4567", "http://127.0.0.1:4567", "abc", 200},
		{"127.0.0.1:4567", "http://127.0.0.1:4567", "", 403},
		{"127.0.0.1:4567", "https://example.org", "abc", 403},
		{"other", "http://127.0.0.1:4567", "abc", 403},
	} {
		r := httptest.NewRequest("POST", "/config", strings.NewReader("{}"))
		r.Host = tc.host
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("Authorization", "Bearer "+tc.key)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.code || strings.Contains(w.Body.String(), "secret") {
			t.Fatal("access policy failed")
		}
	}
}

func TestStop(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	a := app{done: make(chan struct{}), cancel: cancel}
	go func() { <-ctx.Done(); a.Lock(); close(a.done); a.done = nil; a.Unlock() }()
	var wg sync.WaitGroup
	for range 5 {
		wg.Add(1)
		go func() { defer wg.Done(); a.stop(true) }()
	}
	wg.Wait()
	if a.done != nil || a.stopping != 0 {
		t.Fatal("task still active")
	}
}
