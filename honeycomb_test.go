package service

import (
	"context"
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/hivemindd/kit/honeycomb/model"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestSearchHoneycombs_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockRabbitMQ := NewMockRabbitMQClient(ctrl)
	logger := zap.NewNop()
	client := &HoneycombClient{store: mockStore, logger: logger, rabbitMQClient: mockRabbitMQ}

	ctx := context.Background()
	searchKey := "test"
	offset, limit := 0, 10
	expected := []model.Honeycomb{
		{DocumentID: "doc1", Name: "Honeycomb 1", CreatedBy: "user1"},
		{DocumentID: "doc2", Name: "Honeycomb 2", CreatedBy: "user2"},
	}
	mockStore.EXPECT().SearchHoneycombs(ctx, &searchKey, offset, limit).Return(expected, nil)

	honeycombs, err := client.SearchHoneycombs(ctx, &searchKey, offset, limit)
	assert.NoError(t, err)
	assert.Equal(t, expected, honeycombs)
}

func TestSearchHoneycombs_StoreError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockRabbitMQ := NewMockRabbitMQClient(ctrl)
	logger := zap.NewNop()
	client := &HoneycombClient{store: mockStore, logger: logger, rabbitMQClient: mockRabbitMQ}

	ctx := context.Background()
	searchKey := "test"
	offset, limit := 0, 10
	expectedErr := errors.New("db error")
	mockStore.EXPECT().SearchHoneycombs(ctx, &searchKey, offset, limit).Return(nil, expectedErr)

	honeycombs, err := client.SearchHoneycombs(ctx, &searchKey, offset, limit)
	assert.Error(t, err)
	assert.Nil(t, honeycombs)
	assert.Equal(t, expectedErr, err)
}

func TestSearchHoneycombs_EmptyResult(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockStore := NewMockAggregateStoreTx(ctrl)
	mockRabbitMQ := NewMockRabbitMQClient(ctrl)
	logger := zap.NewNop()
	client := &HoneycombClient{store: mockStore, logger: logger, rabbitMQClient: mockRabbitMQ}

	ctx := context.Background()
	searchKey := "test"
	offset, limit := 0, 10
	mockStore.EXPECT().SearchHoneycombs(ctx, &searchKey, offset, limit).Return([]model.Honeycomb{}, nil)

	honeycombs, err := client.SearchHoneycombs(ctx, &searchKey, offset, limit)
	assert.NoError(t, err)
	assert.Empty(t, honeycombs)
}
