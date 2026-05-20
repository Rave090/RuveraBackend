package banner

import "context"

type Service interface {
	GetActive(ctx context.Context) ([]ActiveBanner, error)
}
