package notification

import "context"

type Service interface {
	GetUnreadCount(ctx context.Context, userID string) (*UnreadCount, error)
}
