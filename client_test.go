package aqueduct_test

import (
	"context"
	"net/http"
	"testing"

	aqueduct "github.com/Pjurban-TOC/aqueduct-go-sdk"
)

func TestClientCreatesWithAPIKey(t *testing.T) {
	apiKeyFunc := func(ctx context.Context, req *http.Request) error {
		req.Header.Set("X-API-Key", "test-key")
		return nil
	}
	client, err := aqueduct.NewClientWithResponses(
		"https://api.aqueduct.io",
		aqueduct.WithRequestEditorFn(apiKeyFunc),
	)
	if err != nil {
		t.Fatalf("unexpected error creating client: %v", err)
	}
	if client == nil {
		t.Fatal("client is nil")
	}
}

func TestClientCreatesWithBearerToken(t *testing.T) {
	bearerFunc := func(ctx context.Context, req *http.Request) error {
		req.Header.Set("Authorization", "Bearer test-token")
		return nil
	}
	client, err := aqueduct.NewClientWithResponses(
		"https://api.aqueduct.io",
		aqueduct.WithRequestEditorFn(bearerFunc),
	)
	if err != nil {
		t.Fatalf("unexpected error creating client: %v", err)
	}
	if client == nil {
		t.Fatal("client is nil")
	}
}
