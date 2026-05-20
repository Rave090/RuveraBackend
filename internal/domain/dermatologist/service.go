package dermatologist

import "context"

type Service interface {
	GetFeatured(ctx context.Context, limit int) ([]Featured, error)
}
