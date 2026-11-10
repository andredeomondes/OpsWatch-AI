package httpapi

import (
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCredentialBucketsBehindTrustedProxy(t *testing.T) {
	proxies, err := ParseTrustedProxies("192.0.2.20,::1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseTrustedProxies("0.0.0.0/0"); err == nil {
		t.Fatal("allowed an entire network")
	}
	h := New(testStore{}, slog.New(slog.NewTextHandler(io.Discard, nil)), Config{Origin: testOrigin, TrustedProxies: proxies})
	send := func(remote string, values ...string) int {
		req := httptest.NewRequest("POST", testOrigin+"/api/auth/login", strings.NewReader("{}"))
		req.RemoteAddr = remote
		req.Header.Set("Origin", testOrigin)
		req.Header.Set("Content-Type", "application/json")
		for _, value := range values {
			req.Header.Add("X-Forwarded-For", value)
		}
		res := httptest.NewRecorder()
		h.ServeHTTP(res, req)
		return res.Code
	}
	for range 8 {
		if got := send("192.0.2.20:32000", "198.51.100.30"); got != 400 {
			t.Fatal(got)
		}
		if got := send("192.0.2.21:32000", "198.51.100.31"); got != 400 {
			t.Fatal(got)
		}
	}
	if got := send("192.0.2.20:32001", "198.51.100.30"); got != 429 {
		t.Fatal(got)
	}
	if got := send("192.0.2.20:32001", "198.51.100.31"); got != 400 {
		t.Fatal(got)
	}
	if got := send("192.0.2.21:32001", "198.51.100.32"); got != 429 {
		t.Fatal(got)
	}
	for range 8 {
		if got := send("192.0.2.20:32000", "198.51.100.30, 198.51.100.32"); got != 400 {
			t.Fatal(got)
		}
	}
	if got := send("192.0.2.20:32000", "198.51.100.33", "198.51.100.34"); got != 429 {
		t.Fatal(got)
	}
}
