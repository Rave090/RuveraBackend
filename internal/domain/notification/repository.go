package notification

import "context"

type Repository interface {
	GetUnreadCount(ctx context.Context, userID string) (int, error)
}
