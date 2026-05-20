package service

import (
	"context"

	dermdomain "github.com/pravakarpaudel/RuveraAi/internal/domain/dermatologist"
	"github.com/pravakarpaudel/RuveraAi/pkg/apierror"
)

type DermatologistService struct {
	repo dermdomain.Repository
}

func NewDermatologistService(repo dermdomain.Repository) *DermatologistService {
	return &DermatologistService{repo: repo}
}

func (s *DermatologistService) GetFeatured(ctx context.Context, limit int) ([]dermdomain.Featured, error) {
	if limit <= 0 {
		limit = 3
	}
	items, err := s.repo.GetFeatured(ctx, limit)
	if err != nil {
		return nil, apierror.ServerError()
	}

	result := make([]dermdomain.Featured, len(items))
	for i, d := range items {
		result[i] = dermdomain.Featured{
			ID:              d.ID,
			Name:            d.Name,
			Specialization:  d.Specialization,
			Rating:          d.Rating,
			ReviewCount:     d.ReviewCount,
			AvatarURL:       d.AvatarURL,
			IsOnline:        d.IsOnline,
			YearsExperience: d.YearsExperience,
			ConsultationFee: d.ConsultationFee,
			Currency:        d.Currency,
		}
	}
	return result, nil
}
