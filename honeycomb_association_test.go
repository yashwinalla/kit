package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/hivemindd/kit/honeycomb/model"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestCreateAndAssociateHoneycombs_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockRabbitMQ := NewMockRabbitMQClient(ctrl)
	logger := zap.NewNop()
	client := &HoneycombClient{store: mockStore, logger: logger, rabbitMQClient: mockRabbitMQ, honeycombEventsQueue: "test-queue"}

	ctx := context.Background()
	userID := "user1"
	honeycombs := []string{"h1", "h2"}
	associationType := model.HIVE_ASSOCIATION
	associationID := "a1"
	honeycombIDs := []uint{1, 2}
	createdHoneycombs := []model.Honeycomb{
		{DocumentID: "doc1", Name: "h1", CreatedBy: userID},
		{DocumentID: "doc2", Name: "h2", CreatedBy: userID},
	}
	// Set IDs for the created honeycombs
	createdHoneycombs[0].ID = 1
	createdHoneycombs[1].ID = 2

	mockStore.EXPECT().InTx(ctx, gomock.Any()).DoAndReturn(
		func(ctx context.Context, f TxF) error {
			// Simulate the transactional function
			return f(ctx, mockStore)
		},
	)
	mockStore.EXPECT().CreateHoneycombsIfNotExists(ctx, honeycombs, userID).Return(createdHoneycombs, nil)
	mockStore.EXPECT().DeleteHoneycombAssociations(ctx, associationType, associationID).Return(nil)
	mockStore.EXPECT().CreateHoneycombAssociations(ctx, associationType, associationID, honeycombIDs).Return(nil)
	mockRabbitMQ.EXPECT().PublishJSON("", "test-queue", true, gomock.Any()).Return(nil)

	err := client.CreateAndAssociateHoneycombs(ctx, userID, honeycombs, associationType, associationID)
	assert.NoError(t, err)

	// Wait for goroutine to complete
	time.Sleep(10 * time.Millisecond)
}

func TestCreateAndAssociateHoneycombs_CreateHoneycombs_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockRabbitMQ := NewMockRabbitMQClient(ctrl)
	logger := zap.NewNop()
	client := &HoneycombClient{store: mockStore, logger: logger, rabbitMQClient: mockRabbitMQ, honeycombEventsQueue: "test-queue"}

	ctx := context.Background()
	userID := "user1"
	honeycombs := []string{"h1", "h2"}
	associationType := model.HIVE_ASSOCIATION
	associationID := "a1"
	expectedErr := errors.New("create honeycombs error")

	mockStore.EXPECT().InTx(ctx, gomock.Any()).DoAndReturn(
		func(ctx context.Context, f TxF) error {
			return f(ctx, mockStore)
		},
	)
	mockStore.EXPECT().CreateHoneycombsIfNotExists(ctx, honeycombs, userID).Return(nil, expectedErr)

	err := client.CreateAndAssociateHoneycombs(ctx, userID, honeycombs, associationType, associationID)
	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
}

func TestCreateAndAssociateHoneycombs_DeleteAssociations_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockRabbitMQ := NewMockRabbitMQClient(ctrl)
	logger := zap.NewNop()
	client := &HoneycombClient{store: mockStore, logger: logger, rabbitMQClient: mockRabbitMQ, honeycombEventsQueue: "test-queue"}

	ctx := context.Background()
	userID := "user1"
	honeycombs := []string{"h1", "h2"}
	associationType := model.HIVE_ASSOCIATION
	associationID := "a1"
	createdHoneycombs := []model.Honeycomb{
		{DocumentID: "doc1", Name: "h1", CreatedBy: userID},
		{DocumentID: "doc2", Name: "h2", CreatedBy: userID},
	}
	expectedErr := errors.New("delete associations error")

	mockStore.EXPECT().InTx(ctx, gomock.Any()).DoAndReturn(
		func(ctx context.Context, f TxF) error {
			return f(ctx, mockStore)
		},
	)
	mockStore.EXPECT().CreateHoneycombsIfNotExists(ctx, honeycombs, userID).Return(createdHoneycombs, nil)
	mockStore.EXPECT().DeleteHoneycombAssociations(ctx, associationType, associationID).Return(expectedErr)

	err := client.CreateAndAssociateHoneycombs(ctx, userID, honeycombs, associationType, associationID)
	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
}

func TestCreateAndAssociateHoneycombs_CreateAssociations_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockRabbitMQ := NewMockRabbitMQClient(ctrl)
	logger := zap.NewNop()
	client := &HoneycombClient{store: mockStore, logger: logger, rabbitMQClient: mockRabbitMQ, honeycombEventsQueue: "test-queue"}

	ctx := context.Background()
	userID := "user1"
	honeycombs := []string{"h1", "h2"}
	associationType := model.HIVE_ASSOCIATION
	associationID := "a1"
	createdHoneycombs := []model.Honeycomb{
		{DocumentID: "doc1", Name: "h1", CreatedBy: userID},
		{DocumentID: "doc2", Name: "h2", CreatedBy: userID},
	}
	// Set IDs for the created honeycombs
	createdHoneycombs[0].ID = 1
	createdHoneycombs[1].ID = 2
	honeycombIDs := []uint{1, 2}
	expectedErr := errors.New("create associations error")

	mockStore.EXPECT().InTx(ctx, gomock.Any()).DoAndReturn(
		func(ctx context.Context, f TxF) error {
			return f(ctx, mockStore)
		},
	)
	mockStore.EXPECT().CreateHoneycombsIfNotExists(ctx, honeycombs, userID).Return(createdHoneycombs, nil)
	mockStore.EXPECT().DeleteHoneycombAssociations(ctx, associationType, associationID).Return(nil)
	mockStore.EXPECT().CreateHoneycombAssociations(ctx, associationType, associationID, honeycombIDs).Return(expectedErr)

	err := client.CreateAndAssociateHoneycombs(ctx, userID, honeycombs, associationType, associationID)
	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
}

func TestGetAssociatedHoneycombs_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockRabbitMQ := NewMockRabbitMQClient(ctrl)
	logger := zap.NewNop()
	client := &HoneycombClient{store: mockStore, logger: logger, rabbitMQClient: mockRabbitMQ}

	ctx := context.Background()
	associationType := model.HIVE_ASSOCIATION
	associationID := "a1"
	expected := []model.Honeycomb{
		{DocumentID: "doc1", Name: "Honeycomb 1", CreatedBy: "user1"},
	}
	mockStore.EXPECT().GetAssociatedHoneycombs(ctx, associationType, associationID).Return(expected, nil)

	honeycombs, err := client.GetAssociatedHoneycombs(ctx, associationType, associationID)
	assert.NoError(t, err)
	assert.Equal(t, expected, honeycombs)
}

func TestGetAssociatedHoneycombs_StoreError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockRabbitMQ := NewMockRabbitMQClient(ctrl)
	logger := zap.NewNop()
	client := &HoneycombClient{store: mockStore, logger: logger, rabbitMQClient: mockRabbitMQ}

	ctx := context.Background()
	associationType := model.HIVE_ASSOCIATION
	associationID := "a1"
	expectedErr := errors.New("db error")
	mockStore.EXPECT().GetAssociatedHoneycombs(ctx, associationType, associationID).Return(nil, expectedErr)

	honeycombs, err := client.GetAssociatedHoneycombs(ctx, associationType, associationID)
	assert.Error(t, err)
	assert.Nil(t, honeycombs)
	assert.Equal(t, expectedErr, err)
}

func TestDeleteAssociatedHoneycombs_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockRabbitMQ := NewMockRabbitMQClient(ctrl)
	logger := zap.NewNop()
	client := &HoneycombClient{store: mockStore, logger: logger, rabbitMQClient: mockRabbitMQ}

	ctx := context.Background()
	associationType := model.HIVE_ASSOCIATION
	associationID := "a1"
	mockStore.EXPECT().DeleteAssociatedHoneycombs(ctx, associationType, associationID).Return(nil)

	err := client.DeleteAssociatedHoneycombs(ctx, associationType, associationID)
	assert.NoError(t, err)
}

func TestDeleteAssociatedHoneycombs_StoreError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockRabbitMQ := NewMockRabbitMQClient(ctrl)
	logger := zap.NewNop()
	client := &HoneycombClient{store: mockStore, logger: logger, rabbitMQClient: mockRabbitMQ}

	ctx := context.Background()
	associationType := model.HIVE_ASSOCIATION
	associationID := "a1"
	expectedErr := errors.New("delete error")
	mockStore.EXPECT().DeleteAssociatedHoneycombs(ctx, associationType, associationID).Return(expectedErr)

	err := client.DeleteAssociatedHoneycombs(ctx, associationType, associationID)
	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
}

func TestConvertToHoneycombEvent(t *testing.T) {
	honeycombs := []model.Honeycomb{
		{DocumentID: "doc1", Name: "Honeycomb 1", CreatedBy: "user1"},
		{DocumentID: "doc2", Name: "Honeycomb 2", CreatedBy: "user2"},
	}

	event := convertToHoneycombEvent(honeycombs)

	assert.Len(t, event, 2)
	assert.Equal(t, "doc1", event[0].HoneycombID)
	assert.Equal(t, "Honeycomb 1", event[0].HoneycombName)
	assert.Equal(t, "doc2", event[1].HoneycombID)
	assert.Equal(t, "Honeycomb 2", event[1].HoneycombName)
}

func TestConvertToHoneycombEvent_EmptySlice(t *testing.T) {
	honeycombs := []model.Honeycomb{}

	event := convertToHoneycombEvent(honeycombs)

	assert.Len(t, event, 0)
}

func TestPublishHoneycombEvent_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockRabbitMQ := NewMockRabbitMQClient(ctrl)
	logger := zap.NewNop()
	client := &HoneycombClient{rabbitMQClient: mockRabbitMQ, logger: logger, honeycombEventsQueue: "test-queue"}

	event := model.HoneycombEvent{
		{HoneycombID: "doc1", HoneycombName: "Honeycomb 1"},
		{HoneycombID: "doc2", HoneycombName: "Honeycomb 2"},
	}

	mockRabbitMQ.EXPECT().PublishJSON("", "test-queue", true, event).Return(nil)

	err := client.publishHoneycombEvent(event)
	assert.NoError(t, err)
}

func TestPublishHoneycombEvent_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockRabbitMQ := NewMockRabbitMQClient(ctrl)
	logger := zap.NewNop()
	client := &HoneycombClient{rabbitMQClient: mockRabbitMQ, logger: logger, honeycombEventsQueue: "test-queue"}

	event := model.HoneycombEvent{
		{HoneycombID: "doc1", HoneycombName: "Honeycomb 1"},
	}
	expectedErr := errors.New("publish error")

	mockRabbitMQ.EXPECT().PublishJSON("", "test-queue", true, event).Return(expectedErr)

	err := client.publishHoneycombEvent(event)
	assert.Error(t, err)
	assert.Equal(t, expectedErr, err)
}
