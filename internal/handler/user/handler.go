package userhandler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pravakarpaudel/RuveraAi/internal/domain/user"
	"github.com/pravakarpaudel/RuveraAi/internal/handler/shared"
	"github.com/pravakarpaudel/RuveraAi/internal/middleware"
	jwtpkg "github.com/pravakarpaudel/RuveraAi/pkg/jwt"
	"github.com/pravakarpaudel/RuveraAi/pkg/response"
)

type Handler struct {
	svc user.Service
}

func New(svc user.Service) *Handler {
	return &Handler{svc: svc}
}

// GetMe handles GET /users/me
func (h *Handler) GetMe(c *gin.Context) {
	claims := c.MustGet(middleware.ClaimsKey).(*jwtpkg.Claims)

	profile, err := h.svc.GetMe(c.Request.Context(), claims.Sub)
	if err != nil {
		response.Error(c, shared.ToAppError(err))
		return
	}
	response.Success(c, http.StatusOK, profile)
}
