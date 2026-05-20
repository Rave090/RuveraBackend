package homehandler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	bannerdomain "github.com/pravakarpaudel/RuveraAi/internal/domain/banner"
	dermdomain "github.com/pravakarpaudel/RuveraAi/internal/domain/dermatologist"
	"github.com/pravakarpaudel/RuveraAi/internal/handler/shared"
	"github.com/pravakarpaudel/RuveraAi/pkg/response"
)

type Handler struct {
	dermSvc   dermdomain.Service
	bannerSvc bannerdomain.Service
}

func New(dermSvc dermdomain.Service, bannerSvc bannerdomain.Service) *Handler {
	return &Handler{dermSvc: dermSvc, bannerSvc: bannerSvc}
}

// GetDermatologists handles GET /home/dermatologists
func (h *Handler) GetDermatologists(c *gin.Context) {
	limit := 3
	if raw := c.Query("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}

	items, err := h.dermSvc.GetFeatured(c.Request.Context(), limit)
	if err != nil {
		response.Error(c, shared.ToAppError(err))
		return
	}
	if items == nil {
		items = []dermdomain.Featured{}
	}
	response.Success(c, http.StatusOK, gin.H{"data": items})
}

// GetBanners handles GET /home/banners
func (h *Handler) GetBanners(c *gin.Context) {
	items, err := h.bannerSvc.GetActive(c.Request.Context())
	if err != nil {
		response.Error(c, shared.ToAppError(err))
		return
	}
	if items == nil {
		items = []bannerdomain.ActiveBanner{}
	}
	response.Success(c, http.StatusOK, gin.H{"data": items})
}
