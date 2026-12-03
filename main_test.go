package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(io.Discard, nil))
}

func TestHealthz(t *testing.T) {
	h := newHandler(discardLogger())
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	if rr.Body.String() != "ok\n" {
		t.Fatalf("body = %q, want %q", rr.Body.String(), "ok\n")
	}
}

func TestHealthzMethodNotAllowed(t *testing.T) {
	h := newHandler(discardLogger())
	req := httptest.NewRequest(http.MethodPost, "/healthz", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rr.Code)
	}
}

func TestWebhookLogsDelivery(t *testing.T) {
	var buf bytes.Buffer
	h := newHandler(slog.New(slog.NewJSONHandler(&buf, nil)))
	payload := `{"zen":"keep it logically awesome"}`
	req := httptest.NewRequest(http.MethodPost, "/github/webhook", strings.NewReader(payload))
	req.Header.Set("X-GitHub-Event", "ping")
	req.Header.Set("X-GitHub-Delivery", "deliv-1")
	req.Header.Set("X-Hub-Signature-256", "sha256=abc")

	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}

	var rec map[string]any
	if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
		t.Fatalf("log line: %v\n%s", err, buf.String())
	}
	if rec["msg"] != "webhook" || rec["event"] != "ping" || rec["delivery"] != "deliv-1" {
		t.Fatalf("log = %#v", rec)
	}
	if rec["signature_present"] != true {
		t.Fatalf("signature_present = %#v, want true", rec["signature_present"])
	}
	if rec["body"] != payload {
		t.Fatalf("body = %#v", rec["body"])
	}
	if strings.Contains(buf.String(), "sha256=abc") {
		t.Fatal("log included the signature value")
	}
}

func TestWebhookAcceptsUnsigned(t *testing.T) {
	var buf bytes.Buffer
	h := newHandler(slog.New(slog.NewJSONHandler(&buf, nil)))
	req := httptest.NewRequest(http.MethodPost, "/github/webhook", strings.NewReader(`{}`))
	req.Header.Set("X-GitHub-Event", "push")
	req.Header.Set("X-GitHub-Delivery", "deliv-2")

	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	var rec map[string]any
	if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
		t.Fatal(err)
	}
	if rec["signature_present"] != false {
		t.Fatalf("signature_present = %#v, want false", rec["signature_present"])
	}
}

func TestWebhookMethodNotAllowed(t *testing.T) {
	h := newHandler(discardLogger())
	req := httptest.NewRequest(http.MethodGet, "/github/webhook", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rr.Code)
	}
	if !strings.Contains(rr.Header().Get("Allow"), http.MethodPost) {
		t.Fatalf("Allow = %q, want POST", rr.Header().Get("Allow"))
	}
}
