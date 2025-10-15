package client

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/api/option"
)

func TestNewFirestoreClient_Success(t *testing.T) {
	// This test would require a real Firestore project or emulator
	// For now, we'll test the error handling path

	ctx := context.Background()
	projectID := "test-project"

	// Test with invalid credentials to trigger error path
	invalidOpt := option.WithCredentialsFile("/nonexistent/file.json")

	// This should fail and call log.Fatalf, which would terminate the test
	// In a real test environment, you'd use a test project or emulator
	assert.Panics(t, func() {
		NewFirestoreClient(ctx, projectID, invalidOpt)
	})
}

func TestNewFirestoreClient_EmptyProjectID(t *testing.T) {
	ctx := context.Background()
	projectID := ""

	// Test with invalid project ID
	invalidOpt := option.WithCredentialsFile("/nonexistent/file.json")

	assert.Panics(t, func() {
		NewFirestoreClient(ctx, projectID, invalidOpt)
	})
}

func TestNewFirestoreClient_NilContext(t *testing.T) {
	// This test would require a real Firestore project or emulator
	// For now, we'll test the error handling path

	projectID := "test-project"
	invalidOpt := option.WithCredentialsFile("/nonexistent/file.json")

	// This should fail and call log.Fatalf
	assert.Panics(t, func() {
		NewFirestoreClient(nil, projectID, invalidOpt)
	})
}

// TestNewFirestoreClient_Integration is an integration test that would require
// a real Firestore project or emulator to run
func TestNewFirestoreClient_Integration(t *testing.T) {
	t.Skip("Integration test - requires real Firestore project or emulator")

	ctx := context.Background()
	projectID := "test-project"

	// This would require valid credentials or emulator setup
	opt := option.WithCredentialsFile("path/to/credentials.json")

	client := NewFirestoreClient(ctx, projectID, opt)
	assert.NotNil(t, client)

	// Test that we can perform basic operations
	collection := client.Collection("test")
	assert.NotNil(t, collection)
}

// TestNewFirestoreClient_WithEmulator tests the client creation with emulator
func TestNewFirestoreClient_WithEmulator(t *testing.T) {
	t.Skip("Integration test - requires Firestore emulator")

	ctx := context.Background()
	projectID := "test-project"

	// Use emulator option
	opt := option.WithoutAuthentication()

	client := NewFirestoreClient(ctx, projectID, opt)
	assert.NotNil(t, client)
}
