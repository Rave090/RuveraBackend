package service

import (
	"context"

	notifydomain "github.com/pravakarpaudel/RuveraAi/internal/domain/notification"
	"github.com/pravakarpaudel/RuveraAi/pkg/apierror"
)

type NotificationService struct {
	repo notifydomain.Repository
}

func NewNotificationService(repo notifydomain.Repository) *NotificationService {
	return &NotificationService{repo: repo}
}

func (s *NotificationService) GetUnreadCount(ctx context.Context, userID string) (*notifydomain.UnreadCount, error) {
	count, err := s.repo.GetUnreadCount(ctx, userID)
	if err != nil {
		return nil, apierror.ServerError()
	}
	return &notifydomain.UnreadCount{Count: count}, nil
}
