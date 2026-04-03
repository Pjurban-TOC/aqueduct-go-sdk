package aqueduct_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	aqueduct "github.com/Pjurban-TOC/aqueduct-go-sdk"
)

// TestClientWithAPIKey verifies that WithRequestEditorFn actually sets the
// Authorization header on outgoing requests.
func TestClientWithAPIKey(t *testing.T) {
	var capturedAuth string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	client, err := aqueduct.NewClientWithResponses(
		ts.URL,
		aqueduct.WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
			req.Header.Set("Authorization", "Bearer test-key")
			return nil
		}),
	)
	if err != nil {
		t.Fatalf("unexpected error creating client: %v", err)
	}

	// GetJwks is the simplest generated method — no required params beyond ctx.
	_, _ = client.GetJwks(context.Background())

	if capturedAuth != "Bearer test-key" {
		t.Errorf("expected Authorization header %q, got %q", "Bearer test-key", capturedAuth)
	}
}

// TestClientBearerAuth verifies that a different bearer token value is also
// correctly forwarded on outgoing requests.
func TestClientBearerAuth(t *testing.T) {
	var capturedAuth string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	const token = "Bearer eyJhbGciOiJSUzI1NiJ9.test"

	client, err := aqueduct.NewClientWithResponses(
		ts.URL,
		aqueduct.WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
			req.Header.Set("Authorization", token)
			return nil
		}),
	)
	if err != nil {
		t.Fatalf("unexpected error creating client: %v", err)
	}

	_, _ = client.GetJwks(context.Background())

	if capturedAuth != token {
		t.Errorf("expected Authorization header %q, got %q", token, capturedAuth)
	}
}

// TestClientAPIKeyHeader verifies that an API key can be injected via the
// X-API-Key header using a RequestEditorFn.
func TestClientAPIKeyHeader(t *testing.T) {
	var capturedAPIKey string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedAPIKey = r.Header.Get("X-API-Key")
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	const apiKey = "aq_test_key_abc123"

	client, err := aqueduct.NewClientWithResponses(
		ts.URL,
		aqueduct.WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
			req.Header.Set("X-API-Key", apiKey)
			return nil
		}),
	)
	if err != nil {
		t.Fatalf("unexpected error creating client: %v", err)
	}

	_, _ = client.GetJwks(context.Background())

	if capturedAPIKey != apiKey {
		t.Errorf("expected X-API-Key header %q, got %q", apiKey, capturedAPIKey)
	}
}
