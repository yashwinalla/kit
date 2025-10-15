package client

import (
	"context"
	"log"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/option"
)

func NewFirestoreClient(ctx context.Context, projectID string, opt option.ClientOption) *firestore.Client {
	client, err := firestore.NewClient(ctx, projectID, opt)
	if err != nil {
		log.Fatalf("failed to create Firestore client: %v", err)
	}
	return client
}
