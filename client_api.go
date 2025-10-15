package service

import (
	"context"

	"github.com/hivemindd/kit/honeycomb/model"
)

type HoneycombClientAPI interface {
	SearchHoneycombs(ctx context.Context, searchKey *string, offset, limit int) ([]model.Honeycomb, error)
	CreateAndAssociateHoneycombs(ctx context.Context, userID string, honeycombs []string, associationType model.ASSOCIATION_TYPE, associationID string) error
	GetAssociatedHoneycombs(ctx context.Context, associationType model.ASSOCIATION_TYPE, associationID string) ([]model.Honeycomb, error)
	DeleteAssociatedHoneycombs(ctx context.Context, associationType model.ASSOCIATION_TYPE, associationID string) error
}
