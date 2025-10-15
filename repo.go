package service

import (
	"context"
	"time"

	"github.com/hivemindd/kit/notification/model"

	"cloud.google.com/go/firestore"
	"github.com/google/uuid"
)

type Repository interface {
	CreateNotification(ctx context.Context, n *model.Notification) error
}

type firestoreRepo struct {
	client *firestore.Client
}

func NewFirestoreRepository(client *firestore.Client) Repository {
	return &firestoreRepo{client: client}
}

func (r *firestoreRepo) CreateNotification(ctx context.Context, n *model.Notification) error {
	n.ID = uuid.New().String()
	n.CreatedAt = time.Now()
	_, _, err := r.client.Collection("notifications").Doc(n.ToUserID).Collection("items").Add(ctx, n)
	return err
}
