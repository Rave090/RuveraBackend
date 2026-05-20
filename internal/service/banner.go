package service

import (
	"context"

	bannerdomain "github.com/pravakarpaudel/RuveraAi/internal/domain/banner"
	"github.com/pravakarpaudel/RuveraAi/pkg/apierror"
)

type BannerService struct {
	repo bannerdomain.Repository
}

func NewBannerService(repo bannerdomain.Repository) *BannerService {
	return &BannerService{repo: repo}
}

func (s *BannerService) GetActive(ctx context.Context) ([]bannerdomain.ActiveBanner, error) {
	items, err := s.repo.GetActive(ctx)
	if err != nil {
		return nil, apierror.ServerError()
	}

	result := make([]bannerdomain.ActiveBanner, len(items))
	for i, b := range items {
		result[i] = bannerdomain.ActiveBanner{
			ID:        b.ID,
			ImageURL:  b.ImageURL,
			Title:     b.Title,
			Subtitle:  b.Subtitle,
			CtaLabel:  b.CtaLabel,
			CtaRoute:  b.CtaRoute,
			ExpiresAt: b.ExpiresAt,
		}
	}
	return result, nil
}
