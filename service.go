package service

import (
	"context"
	"time"

	"github.com/hivemindd/kit/notification/model"
)

type NotificationService struct {
	repo Repository
}

func NewNotificationService(repo Repository) *NotificationService {
	return &NotificationService{repo: repo}
}

func (s *NotificationService) Create(
	ctx context.Context,
	fromUser, toUser, notifType, message string,
	metadata map[string]interface{}, expireAt time.Time,
) error {
	notif := &model.Notification{
		FromUserID: fromUser,
		ToUserID:   toUser,
		Type:       notifType,
		Message:    message,
		Metadata:   metadata,
		IsRead:     false,
		ExpireAt:   expireAt,
	}
	return s.repo.CreateNotification(ctx, notif)
}
