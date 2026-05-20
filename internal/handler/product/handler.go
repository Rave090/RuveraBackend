package producthandler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	productdomain "github.com/pravakarpaudel/RuveraAi/internal/domain/product"
	"github.com/pravakarpaudel/RuveraAi/internal/domain/skinanalysis"
	"github.com/pravakarpaudel/RuveraAi/internal/handler/shared"
	"github.com/pravakarpaudel/RuveraAi/internal/middleware"
	jwtpkg "github.com/pravakarpaudel/RuveraAi/pkg/jwt"
	"github.com/pravakarpaudel/RuveraAi/pkg/pagination"
	"github.com/pravakarpaudel/RuveraAi/pkg/response"
)

type Handler struct {
	productSvc      productdomain.Service
	skinAnalysisSvc skinanalysis.Service
}

func New(productSvc productdomain.Service, skinAnalysisSvc skinanalysis.Service) *Handler {
	return &Handler{productSvc: productSvc, skinAnalysisSvc: skinAnalysisSvc}
}

// listQuery binds GET /products query parameters.
type listQuery struct {
	Search      string   `form:"query"`
	Category    string   `form:"category"`
	MinPrice    *float64 `form:"minPrice"`
	MaxPrice    *float64 `form:"maxPrice"`
	MinRating   *float64 `form:"minRating"`
	InStockOnly bool     `form:"inStockOnly"`
	Page        int      `form:"page"`
	PageSize    int      `form:"pageSize"`
}

func (q *listQuery) paginationQuery() pagination.Query {
	pq := pagination.Query{Page: q.Page, PageSize: q.PageSize}
	pq.Normalize()
	return pq
}

// List handles GET /products
func (h *Handler) List(c *gin.Context) {
	claims := c.MustGet(middleware.ClaimsKey).(*jwtpkg.Claims)

	var q listQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Error(c, shared.ToAppError(err))
		return
	}
	pq := q.paginationQuery()

	// Best-effort: fetch recommended categories for "Matched" badge.
	recommended := h.recommendedCategories(c, claims.Sub)

	f := productdomain.ListFilter{
		Search:      q.Search,
		Category:    q.Category,
		MinPrice:    q.MinPrice,
		MaxPrice:    q.MaxPrice,
		MinRating:   q.MinRating,
		InStockOnly: q.InStockOnly,
	}

	page, err := h.productSvc.List(c.Request.Context(), claims.Sub, f, recommended, pq)
	if err != nil {
		response.Error(c, shared.ToAppError(err))
		return
	}
	response.Success(c, http.StatusOK, page)
}

// GetByID handles GET /products/:id
func (h *Handler) GetByID(c *gin.Context) {
	claims := c.MustGet(middleware.ClaimsKey).(*jwtpkg.Claims)
	productID := c.Param("id")

	detail, err := h.productSvc.GetByID(c.Request.Context(), claims.Sub, productID)
	if err != nil {
		response.Error(c, shared.ToAppError(err))
		return
	}

	// Best-effort: apply "Matched" badge when the product category fits the user.
	recommended := h.recommendedCategories(c, claims.Sub)
	for _, cat := range recommended {
		if cat == detail.Category {
			badge := "Matched"
			detail.Badge = &badge
			break
		}
	}

	response.Success(c, http.StatusOK, detail)
}

// GetTrending handles GET /products/trending
func (h *Handler) GetTrending(c *gin.Context) {
	claims := c.MustGet(middleware.ClaimsKey).(*jwtpkg.Claims)

	recommended := h.recommendedCategories(c, claims.Sub)

	items, err := h.productSvc.GetTrending(c.Request.Context(), claims.Sub, recommended)
	if err != nil {
		response.Error(c, shared.ToAppError(err))
		return
	}
	response.Success(c, http.StatusOK, items)
}

// GetBestSellers handles GET /products/bestsellers
func (h *Handler) GetBestSellers(c *gin.Context) {
	claims := c.MustGet(middleware.ClaimsKey).(*jwtpkg.Claims)

	items, err := h.productSvc.GetBestSellers(c.Request.Context(), claims.Sub)
	if err != nil {
		response.Error(c, shared.ToAppError(err))
		return
	}
	response.Success(c, http.StatusOK, items)
}

// recommendedCategories fetches the user's skin-analysis-derived product categories.
// Errors are silently ignored — callers treat this as best-effort.
func (h *Handler) recommendedCategories(c *gin.Context, userID string) []productdomain.Category {
	rawCats, _ := h.skinAnalysisSvc.GetRecommendedCategories(c.Request.Context(), userID)
	cats := make([]productdomain.Category, len(rawCats))
	for i, s := range rawCats {
		cats[i] = productdomain.Category(s)
	}
	return cats
}
