package service

import (
	"context"

	userdomain "github.com/pravakarpaudel/RuveraAi/internal/domain/user"
	"github.com/pravakarpaudel/RuveraAi/pkg/apierror"
)

type UserService struct {
	users userdomain.Repository
}

func NewUserService(users userdomain.Repository) *UserService {
	return &UserService{users: users}
}

func (s *UserService) GetMe(ctx context.Context, userID string) (*userdomain.HomeProfile, error) {
	u, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, apierror.ServerError()
	}
	if u == nil {
		return nil, apierror.NotFound("user")
	}
	p := u.ToHomeProfile()
	return &p, nil
}
