//go:build integration
// +build integration

package notification

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/api/option"
)

// TestNotificationFlow_Integration tests the complete notification flow
// This test requires a real Firestore project or emulator to run
func TestNotificationFlow_Integration(t *testing.T) {
	t.Skip("Integration test - requires real Firestore project or emulator")

	ctx := context.Background()
	projectID := "test-project"

	// This would require valid credentials or emulator setup
	opt := option.WithCredentialsFile("path/to/credentials.json")

	manager := New(ctx, projectID, opt)
	require.NotNil(t, manager)
	require.NotNil(t, manager.Service)

	// Test creating a notification
	fromUser := "user1"
	toUser := "user2"
	notifType := "message"
	message := "Hello World"
	metadata := map[string]interface{}{
		"priority": "high",
		"channel":  "email",
	}
	expireAt := time.Now().Add(24 * time.Hour)

	err := manager.Service.Create(ctx, fromUser, toUser, notifType, message, metadata, expireAt)
	assert.NoError(t, err)
}

// TestNotificationFlow_WithEmulator tests the complete notification flow with emulator
func TestNotificationFlow_WithEmulator(t *testing.T) {
	t.Skip("Integration test - requires Firestore emulator")

	ctx := context.Background()
	projectID := "test-project"

	// Use emulator option
	opt := option.WithoutAuthentication()

	manager := New(ctx, projectID, opt)
	require.NotNil(t, manager)
	require.NotNil(t, manager.Service)

	// Test creating a notification
	fromUser := "user1"
	toUser := "user2"
	notifType := "message"
	message := "Hello World"
	metadata := map[string]interface{}{
		"priority": "high",
		"channel":  "email",
	}
	expireAt := time.Now().Add(24 * time.Hour)

	err := manager.Service.Create(ctx, fromUser, toUser, notifType, message, metadata, expireAt)
	assert.NoError(t, err)
}

// TestNotificationFlow_MultipleNotifications tests creating multiple notifications
func TestNotificationFlow_MultipleNotifications(t *testing.T) {
	t.Skip("Integration test - requires Firestore project or emulator")

	ctx := context.Background()
	projectID := "test-project"
	opt := option.WithoutAuthentication()

	manager := New(ctx, projectID, opt)
	require.NotNil(t, manager)
	require.NotNil(t, manager.Service)

	// Test creating multiple notifications
	notifications := []struct {
		fromUser  string
		toUser    string
		notifType string
		message   string
		metadata  map[string]interface{}
	}{
		{
			fromUser:  "user1",
			toUser:    "user2",
			notifType: "message",
			message:   "Hello World",
			metadata:  map[string]interface{}{"priority": "high"},
		},
		{
			fromUser:  "user2",
			toUser:    "user1",
			notifType: "reply",
			message:   "Hi there!",
			metadata:  map[string]interface{}{"priority": "medium"},
		},
		{
			fromUser:  "user3",
			toUser:    "user1",
			notifType: "mention",
			message:   "You were mentioned",
			metadata:  map[string]interface{}{"priority": "low"},
		},
	}

	for _, notif := range notifications {
		expireAt := time.Now().Add(24 * time.Hour)
		err := manager.Service.Create(ctx, notif.fromUser, notif.toUser, notif.notifType, notif.message, notif.metadata, expireAt)
		assert.NoError(t, err)
	}
}

// TestNotificationFlow_ErrorHandling tests error handling in the notification flow
func TestNotificationFlow_ErrorHandling(t *testing.T) {
	t.Skip("Integration test - requires Firestore project or emulator")

	ctx := context.Background()
	projectID := "test-project"
	opt := option.WithoutAuthentication()

	manager := New(ctx, projectID, opt)
	require.NotNil(t, manager)
	require.NotNil(t, manager.Service)

	// Test with invalid context (cancelled)
	cancelledCtx, cancel := context.WithCancel(ctx)
	cancel()

	fromUser := "user1"
	toUser := "user2"
	notifType := "message"
	message := "Hello World"
	metadata := map[string]interface{}{}
	expireAt := time.Now().Add(24 * time.Hour)

	err := manager.Service.Create(cancelledCtx, fromUser, toUser, notifType, message, metadata, expireAt)
	assert.Error(t, err)
}

// TestNotificationFlow_ConcurrentNotifications tests concurrent notification creation
func TestNotificationFlow_ConcurrentNotifications(t *testing.T) {
	t.Skip("Integration test - requires Firestore project or emulator")

	ctx := context.Background()
	projectID := "test-project"
	opt := option.WithoutAuthentication()

	manager := New(ctx, projectID, opt)
	require.NotNil(t, manager)
	require.NotNil(t, manager.Service)

	// Test concurrent notification creation
	numNotifications := 10
	done := make(chan error, numNotifications)

	for i := 0; i < numNotifications; i++ {
		go func(i int) {
			fromUser := "user1"
			toUser := "user2"
			notifType := "message"
			message := "Hello World"
			metadata := map[string]interface{}{"index": i}
			expireAt := time.Now().Add(24 * time.Hour)

			err := manager.Service.Create(ctx, fromUser, toUser, notifType, message, metadata, expireAt)
			done <- err
		}(i)
	}

	// Wait for all notifications to complete
	for i := 0; i < numNotifications; i++ {
		err := <-done
		assert.NoError(t, err)
	}
}
