package notificationhandler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	notifydomain "github.com/pravakarpaudel/RuveraAi/internal/domain/notification"
	"github.com/pravakarpaudel/RuveraAi/internal/handler/shared"
	"github.com/pravakarpaudel/RuveraAi/internal/middleware"
	jwtpkg "github.com/pravakarpaudel/RuveraAi/pkg/jwt"
	"github.com/pravakarpaudel/RuveraAi/pkg/response"
)

type Handler struct {
	svc notifydomain.Service
}

func New(svc notifydomain.Service) *Handler {
	return &Handler{svc: svc}
}

// GetUnreadCount handles GET /notifications/unread-count
func (h *Handler) GetUnreadCount(c *gin.Context) {
	claims := c.MustGet(middleware.ClaimsKey).(*jwtpkg.Claims)

	result, err := h.svc.GetUnreadCount(c.Request.Context(), claims.Sub)
	if err != nil {
		response.Error(c, shared.ToAppError(err))
		return
	}
	response.Success(c, http.StatusOK, result)
}
