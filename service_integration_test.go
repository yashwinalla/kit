package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/hivemindd/kit/notification/model"
	"github.com/stretchr/testify/assert"
)

func TestNotificationService_Integration_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockRepository(ctrl)
	service := NewNotificationService(mockRepo)

	ctx := context.Background()
	fromUser := "user1"
	toUser := "user2"
	notifType := "message"
	message := "Hello World"
	metadata := map[string]interface{}{
		"priority": "high",
		"channel":  "email",
	}
	expireAt := time.Now().Add(24 * time.Hour)

	// Setup mock expectation
	mockRepo.EXPECT().
		CreateNotification(ctx, gomock.Any()).
		DoAndReturn(func(ctx context.Context, n *model.Notification) error {
			// Verify the notification object is properly constructed
			assert.Equal(t, fromUser, n.FromUserID)
			assert.Equal(t, toUser, n.ToUserID)
			assert.Equal(t, notifType, n.Type)
			assert.Equal(t, message, n.Message)
			assert.Equal(t, metadata, n.Metadata)
			assert.False(t, n.IsRead)
			assert.Equal(t, expireAt, n.ExpireAt)
			return nil
		})

	err := service.Create(ctx, fromUser, toUser, notifType, message, metadata, expireAt)
	assert.NoError(t, err)
}

func TestNotificationService_Integration_RepositoryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockRepository(ctrl)
	service := NewNotificationService(mockRepo)

	ctx := context.Background()
	fromUser := "user1"
	toUser := "user2"
	notifType := "message"
	message := "Hello World"
	metadata := map[string]interface{}{}
	expireAt := time.Now().Add(24 * time.Hour)

	// Set up repository to return error
	expectedErr := errors.New("database error")
	mockRepo.EXPECT().
		CreateNotification(ctx, gomock.Any()).
		Return(expectedErr)

	err := service.Create(ctx, fromUser, toUser, notifType, message, metadata, expireAt)
	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
}

func TestNotificationService_Integration_MultipleNotifications(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockRepository(ctrl)
	service := NewNotificationService(mockRepo)

	ctx := context.Background()

	// Create multiple notifications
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

	for i, notif := range notifications {
		expireAt := time.Now().Add(24 * time.Hour)

		// Setup mock expectation for each notification
		mockRepo.EXPECT().
			CreateNotification(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, n *model.Notification) error {
				assert.Equal(t, notif.fromUser, n.FromUserID)
				assert.Equal(t, notif.toUser, n.ToUserID)
				assert.Equal(t, notif.notifType, n.Type)
				assert.Equal(t, notif.message, n.Message)
				assert.Equal(t, notif.metadata, n.Metadata)
				return nil
			})

		err := service.Create(ctx, notif.fromUser, notif.toUser, notif.notifType, notif.message, notif.metadata, expireAt)
		assert.NoError(t, err, "Failed to create notification %d", i)
	}
}

func TestNotificationService_Integration_EmptyValues(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockRepository(ctrl)
	service := NewNotificationService(mockRepo)

	ctx := context.Background()
	fromUser := ""
	toUser := ""
	notifType := ""
	message := ""
	metadata := map[string]interface{}{}
	expireAt := time.Now().Add(24 * time.Hour)

	// Setup mock expectation
	mockRepo.EXPECT().
		CreateNotification(ctx, gomock.Any()).
		DoAndReturn(func(ctx context.Context, n *model.Notification) error {
			assert.Equal(t, "", n.FromUserID)
			assert.Equal(t, "", n.ToUserID)
			assert.Equal(t, "", n.Type)
			assert.Equal(t, "", n.Message)
			assert.Equal(t, metadata, n.Metadata)
			return nil
		})

	err := service.Create(ctx, fromUser, toUser, notifType, message, metadata, expireAt)
	assert.NoError(t, err)
}

func TestNotificationService_Integration_NilMetadata(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockRepository(ctrl)
	service := NewNotificationService(mockRepo)

	ctx := context.Background()
	fromUser := "user1"
	toUser := "user2"
	notifType := "message"
	message := "Hello World"
	var metadata map[string]interface{} = nil
	expireAt := time.Now().Add(24 * time.Hour)

	// Setup mock expectation
	mockRepo.EXPECT().
		CreateNotification(ctx, gomock.Any()).
		DoAndReturn(func(ctx context.Context, n *model.Notification) error {
			assert.Nil(t, n.Metadata)
			return nil
		})

	err := service.Create(ctx, fromUser, toUser, notifType, message, metadata, expireAt)
	assert.NoError(t, err)
}

func TestNotificationService_Integration_ComplexMetadata(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockRepository(ctrl)
	service := NewNotificationService(mockRepo)

	ctx := context.Background()
	fromUser := "user1"
	toUser := "user2"
	notifType := "message"
	message := "Hello World"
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
	expireAt := time.Now().Add(24 * time.Hour)

	// Setup mock expectation
	mockRepo.EXPECT().
		CreateNotification(ctx, gomock.Any()).
		DoAndReturn(func(ctx context.Context, n *model.Notification) error {
			assert.Equal(t, metadata, n.Metadata)
			return nil
		})

	err := service.Create(ctx, fromUser, toUser, notifType, message, metadata, expireAt)
	assert.NoError(t, err)
}

func TestNotificationService_Integration_ContextCancellation(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockRepository(ctrl)
	service := NewNotificationService(mockRepo)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel the context immediately

	fromUser := "user1"
	toUser := "user2"
	notifType := "message"
	message := "Hello World"
	metadata := map[string]interface{}{}
	expireAt := time.Now().Add(24 * time.Hour)

	// Setup mock expectation to return context error
	mockRepo.EXPECT().
		CreateNotification(ctx, gomock.Any()).
		Return(context.Canceled)

	err := service.Create(ctx, fromUser, toUser, notifType, message, metadata, expireAt)
	assert.Error(t, err)
	assert.Equal(t, context.Canceled, err)
}
