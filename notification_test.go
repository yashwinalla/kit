package model

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNotification_Struct(t *testing.T) {
	// Test that the Notification struct has all expected fields
	notif := Notification{
		ID:         "test-id",
		FromUserID: "user1",
		ToUserID:   "user2",
		Type:       "message",
		Message:    "Hello World",
		Metadata:   map[string]interface{}{"priority": "high"},
		IsRead:     false,
		CreatedAt:  time.Now(),
		ExpireAt:   time.Now().Add(24 * time.Hour),
	}

	// Test field assignments
	assert.Equal(t, "test-id", notif.ID)
	assert.Equal(t, "user1", notif.FromUserID)
	assert.Equal(t, "user2", notif.ToUserID)
	assert.Equal(t, "message", notif.Type)
	assert.Equal(t, "Hello World", notif.Message)
	assert.Equal(t, map[string]interface{}{"priority": "high"}, notif.Metadata)
	assert.False(t, notif.IsRead)
	assert.False(t, notif.CreatedAt.IsZero())
	assert.False(t, notif.ExpireAt.IsZero())
}

func TestNotification_EmptyStruct(t *testing.T) {
	// Test that the Notification struct can be created with zero values
	notif := Notification{}

	assert.Equal(t, "", notif.ID)
	assert.Equal(t, "", notif.FromUserID)
	assert.Equal(t, "", notif.ToUserID)
	assert.Equal(t, "", notif.Type)
	assert.Equal(t, "", notif.Message)
	assert.Nil(t, notif.Metadata)
	assert.False(t, notif.IsRead)
	assert.True(t, notif.CreatedAt.IsZero())
	assert.True(t, notif.ExpireAt.IsZero())
}

func TestNotification_WithNilMetadata(t *testing.T) {
	// Test that the Notification struct can handle nil metadata
	notif := Notification{
		ID:         "test-id",
		FromUserID: "user1",
		ToUserID:   "user2",
		Type:       "message",
		Message:    "Hello World",
		Metadata:   nil,
		IsRead:     false,
		CreatedAt:  time.Now(),
		ExpireAt:   time.Now().Add(24 * time.Hour),
	}

	assert.Nil(t, notif.Metadata)
}

func TestNotification_WithEmptyMetadata(t *testing.T) {
	// Test that the Notification struct can handle empty metadata
	notif := Notification{
		ID:         "test-id",
		FromUserID: "user1",
		ToUserID:   "user2",
		Type:       "message",
		Message:    "Hello World",
		Metadata:   map[string]interface{}{},
		IsRead:     false,
		CreatedAt:  time.Now(),
		ExpireAt:   time.Now().Add(24 * time.Hour),
	}

	assert.NotNil(t, notif.Metadata)
	assert.Empty(t, notif.Metadata)
}

func TestNotification_WithComplexMetadata(t *testing.T) {
	// Test that the Notification struct can handle complex metadata
	metadata := map[string]interface{}{
		"priority":    "high",
		"channel":     "email",
		"retry_count": 3,
		"tags":        []string{"urgent", "important"},
		"nested": map[string]interface{}{
			"level1": map[string]interface{}{
				"level2": "value",
			},
		},
	}

	notif := Notification{
		ID:         "test-id",
		FromUserID: "user1",
		ToUserID:   "user2",
		Type:       "message",
		Message:    "Hello World",
		Metadata:   metadata,
		IsRead:     false,
		CreatedAt:  time.Now(),
		ExpireAt:   time.Now().Add(24 * time.Hour),
	}

	assert.Equal(t, metadata, notif.Metadata)
}

func TestNotification_TimeFields(t *testing.T) {
	// Test that time fields work correctly
	now := time.Now()
	expireAt := now.Add(24 * time.Hour)

	notif := Notification{
		ID:         "test-id",
		FromUserID: "user1",
		ToUserID:   "user2",
		Type:       "message",
		Message:    "Hello World",
		Metadata:   map[string]interface{}{},
		IsRead:     false,
		CreatedAt:  now,
		ExpireAt:   expireAt,
	}

	assert.Equal(t, now, notif.CreatedAt)
	assert.Equal(t, expireAt, notif.ExpireAt)
	assert.True(t, notif.ExpireAt.After(notif.CreatedAt))
}

func TestNotification_IsReadField(t *testing.T) {
	// Test that IsRead field works correctly
	notif := Notification{
		ID:         "test-id",
		FromUserID: "user1",
		ToUserID:   "user2",
		Type:       "message",
		Message:    "Hello World",
		Metadata:   map[string]interface{}{},
		IsRead:     true,
		CreatedAt:  time.Now(),
		ExpireAt:   time.Now().Add(24 * time.Hour),
	}

	assert.True(t, notif.IsRead)

	notif.IsRead = false
	assert.False(t, notif.IsRead)
}

func TestNotification_FieldTypes(t *testing.T) {
	// Test that all fields have the correct types
	notif := Notification{
		ID:         "test-id",
		FromUserID: "user1",
		ToUserID:   "user2",
		Type:       "message",
		Message:    "Hello World",
		Metadata:   map[string]interface{}{"key": "value"},
		IsRead:     false,
		CreatedAt:  time.Now(),
		ExpireAt:   time.Now().Add(24 * time.Hour),
	}

	// Test string fields
	assert.IsType(t, "", notif.ID)
	assert.IsType(t, "", notif.FromUserID)
	assert.IsType(t, "", notif.ToUserID)
	assert.IsType(t, "", notif.Type)
	assert.IsType(t, "", notif.Message)

	// Test map field
	assert.IsType(t, map[string]interface{}{}, notif.Metadata)

	// Test bool field
	assert.IsType(t, false, notif.IsRead)

	// Test time fields
	assert.IsType(t, time.Time{}, notif.CreatedAt)
	assert.IsType(t, time.Time{}, notif.ExpireAt)
}
