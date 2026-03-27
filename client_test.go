package opengraph

import (
	"net/http"
	"strings"
	"testing"
)

func TestNewClient(t *testing.T) {
	c := NewClient("https://bh.example.com/", "key-id", "secret")
	if c.URL != "https://bh.example.com" {
		t.Errorf("expected trailing slash stripped, got %q", c.URL)
	}
	if c.KeyID != "key-id" || c.KeySecret != "secret" {
		t.Error("credentials not set")
	}
	if c.HTTPClient == nil {
		t.Error("expected non-nil HTTP client")
	}
}

func TestSignRequest(t *testing.T) {
	c := NewClient("https://bh.example.com", "test-key", "test-secret")

	req, _ := http.NewRequest("GET", "https://bh.example.com/api/v2/available-domains", nil)
	if err := c.signRequest(req); err != nil {
		t.Fatalf("signRequest: %v", err)
	}

	auth := req.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "bhesignature ") {
		t.Errorf("expected 'bhesignature ' prefix, got %q", auth)
	}
	if !strings.Contains(auth, "test-key") {
		t.Errorf("expected key ID in auth header")
	}

	if req.Header.Get("RequestDate") == "" {
		t.Error("expected RequestDate header")
	}
	if req.Header.Get("Signature") == "" {
		t.Error("expected Signature header")
	}
}

func TestSignRequest_WithBody(t *testing.T) {
	c := NewClient("https://bh.example.com", "key", "secret")

	body := strings.NewReader(`{"test": true}`)
	req, _ := http.NewRequest("POST", "https://bh.example.com/api/v2/file-upload", body)
	if err := c.signRequest(req); err != nil {
		t.Fatalf("signRequest with body: %v", err)
	}

	if req.Header.Get("Signature") == "" {
		t.Error("expected Signature header")
	}

	// Verify body is still readable after signing
	buf := make([]byte, 100)
	n, _ := req.Body.Read(buf)
	if n == 0 {
		t.Error("body should still be readable after signing")
	}
}
