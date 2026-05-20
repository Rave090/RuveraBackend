package skinanalysishandler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pravakarpaudel/RuveraAi/internal/domain/skinanalysis"
	"github.com/pravakarpaudel/RuveraAi/internal/handler/shared"
	"github.com/pravakarpaudel/RuveraAi/internal/middleware"
	"github.com/pravakarpaudel/RuveraAi/pkg/apierror"
	jwtpkg "github.com/pravakarpaudel/RuveraAi/pkg/jwt"
	"github.com/pravakarpaudel/RuveraAi/pkg/response"
)

type Handler struct {
	svc skinanalysis.Service
}

func New(svc skinanalysis.Service) *Handler {
	return &Handler{svc: svc}
}

// Submit handles POST /skin-analysis
func (h *Handler) Submit(c *gin.Context) {
	claims := c.MustGet(middleware.ClaimsKey).(*jwtpkg.Claims)

	var req skinanalysis.SubmitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apierror.ValidationError(shared.BindingErrors(err)))
		return
	}

	summary, err := h.svc.Submit(c.Request.Context(), claims.Sub, req)
	if err != nil {
		response.Error(c, shared.ToAppError(err))
		return
	}
	response.Success(c, http.StatusCreated, summary)
}

// GetLatest handles GET /skin-analysis/latest
func (h *Handler) GetLatest(c *gin.Context) {
	claims := c.MustGet(middleware.ClaimsKey).(*jwtpkg.Claims)

	summary, err := h.svc.GetLatestSummary(c.Request.Context(), claims.Sub)
	if err != nil {
		response.Error(c, shared.ToAppError(err))
		return
	}
	if summary == nil {
		c.Status(http.StatusNoContent)
		return
	}
	response.Success(c, http.StatusOK, summary)
}

// GetLatestRoutine handles GET /skin-analysis/latest/routine
func (h *Handler) GetLatestRoutine(c *gin.Context) {
	claims := c.MustGet(middleware.ClaimsKey).(*jwtpkg.Claims)

	routine, err := h.svc.GetLatestRoutine(c.Request.Context(), claims.Sub)
	if err != nil {
		response.Error(c, shared.ToAppError(err))
		return
	}
	if routine == nil {
		c.Status(http.StatusNoContent)
		return
	}
	response.Success(c, http.StatusOK, routine)
}
