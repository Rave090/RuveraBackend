package product

import "context"

type Repository interface {
	// List returns a filtered, paginated product list. Total is the count of
	// all matching rows before pagination is applied.
	List(ctx context.Context, userID string, f ListFilter, page, pageSize int) ([]ListedProduct, int, error)

	// GetByID returns the full product including reviews, or nil if not found.
	GetByID(ctx context.Context, productID, userID string) (*ProductDetail, error)

	// GetTrending returns all products where is_trending = true, ordered by
	// rating then review count. No pagination — the set is expected to be small.
	GetTrending(ctx context.Context, userID string) ([]ListedProduct, error)

	// GetBestSellers returns all products where is_best_seller = true, ordered
	// by rating then review count. No pagination.
	GetBestSellers(ctx context.Context, userID string) ([]ListedProduct, error)

	// FindTopByCategories returns the highest-rated in-stock product for each
	// requested category, keyed by category string. Used by the skin-analysis
	// service to link routine steps to real products. Missing categories are
	// absent from the map (no error). Returns an empty map if categories is empty.
	FindTopByCategories(ctx context.Context, categories []string) (map[string]*Product, error)
}
