package model

import "time"

type Notification struct {
	ID         string                 `firestore:"id"`
	FromUserID string                 `firestore:"from_user_id"`
	ToUserID   string                 `firestore:"to_user_id"`
	Type       string                 `firestore:"type"`
	Message    string                 `firestore:"message"`
	Metadata   map[string]interface{} `firestore:"metadata"`
	IsRead     bool                   `firestore:"is_read"`
	CreatedAt  time.Time              `firestore:"created_at"`
	ExpireAt   time.Time              `firestore:"expire_at"`
}
