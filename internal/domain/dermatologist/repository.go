package dermatologist

import "context"

type Repository interface {
	GetFeatured(ctx context.Context, limit int) ([]Dermatologist, error)
}
