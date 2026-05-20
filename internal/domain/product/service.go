package product

import (
	"context"

	"github.com/pravakarpaudel/RuveraAi/pkg/pagination"
)

type Service interface {
	// List returns a paginated, filtered product catalog. recommendedCategories
	// is used to apply the "Matched" badge when a product's category aligns with
	// the user's skin analysis. Pass nil when no analysis exists.
	List(ctx context.Context, userID string, f ListFilter, recommendedCategories []Category, q pagination.Query) (pagination.Page[ListedProduct], error)

	// GetByID returns the full product detail including reviews, or NOT_FOUND.
	GetByID(ctx context.Context, userID, productID string) (*ProductDetail, error)

	// GetTrending returns all trending products as a flat slice (no pagination).
	// Badge is set to "Matched" when the product category is in recommendedCategories,
	// otherwise "Trending".
	GetTrending(ctx context.Context, userID string, recommendedCategories []Category) ([]ListedProduct, error)

	// GetBestSellers returns all bestseller products as a flat slice (no pagination).
	// Badge is "Top Rated" when rating >= 4.5, otherwise "Bestseller".
	GetBestSellers(ctx context.Context, userID string) ([]ListedProduct, error)
}
