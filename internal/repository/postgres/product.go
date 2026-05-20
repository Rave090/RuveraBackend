package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pravakarpaudel/RuveraAi/internal/domain/product"
)

type ProductRepo struct {
	db *pgxpool.Pool
}

func NewProductRepo(db *pgxpool.Pool) *ProductRepo {
	return &ProductRepo{db: db}
}

// productListSelect selects every field needed to populate a ListedProduct.
// $1 is always the caller's userID — used only for the is_favourited LEFT JOIN.
// Additional positional parameters ($2, $3, …) are appended by each query.
const productListSelect = `
	SELECT
		p.id, p.name, p.brand, p.category, p.price, p.original_price,
		p.rating, p.review_count, p.image_url, p.vendor_id, p.description,
		p.is_trending, p.is_discounted, p.is_best_seller, p.in_stock,
		p.tags, p.badge, p.volume, p.skin_type, p.ingredients,
		p.theme_color, p.accent_color,
		CASE WHEN f.user_id IS NOT NULL THEN true ELSE false END AS is_favourited
	FROM products p
	LEFT JOIN user_product_favourites f
		ON f.product_id = p.id AND f.user_id = $1
`

// filterWhere is the shared WHERE fragment for the List endpoint.
// Parameters are $1...$6 for the COUNT query and $2...$7 for the data query
// (because the data query prepends userID as $1 via productListSelect).
const filterWhereCount = `
	WHERE p.deleted_at IS NULL
	  AND ($1 = '' OR (
	        p.name  ILIKE '%' || $1 || '%'
	     OR p.brand ILIKE '%' || $1 || '%'
	     OR array_to_string(p.tags, ' ') ILIKE '%' || $1 || '%'
	  ))
	  AND ($2 = '' OR p.category = $2)
	  AND ($3::float8 IS NULL OR p.price  >= $3)
	  AND ($4::float8 IS NULL OR p.price  <= $4)
	  AND ($5::float8 IS NULL OR p.rating >= $5)
	  AND (NOT $6 OR p.in_stock = true)
`

// filterWhereData is filterWhereCount shifted by one param (userID occupies $1).
const filterWhereData = `
	WHERE p.deleted_at IS NULL
	  AND ($2 = '' OR (
	        p.name  ILIKE '%' || $2 || '%'
	     OR p.brand ILIKE '%' || $2 || '%'
	     OR array_to_string(p.tags, ' ') ILIKE '%' || $2 || '%'
	  ))
	  AND ($3 = '' OR p.category = $3)
	  AND ($4::float8 IS NULL OR p.price  >= $4)
	  AND ($5::float8 IS NULL OR p.price  <= $5)
	  AND ($6::float8 IS NULL OR p.rating >= $6)
	  AND (NOT $7 OR p.in_stock = true)
`

func (r *ProductRepo) List(
	ctx context.Context,
	userID string,
	f product.ListFilter,
	page, pageSize int,
) ([]product.ListedProduct, int, error) {
	offset := (page - 1) * pageSize

	var total int
	err := r.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM products p`+filterWhereCount,
		f.Search, f.Category, f.MinPrice, f.MaxPrice, f.MinRating, f.InStockOnly,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []product.ListedProduct{}, 0, nil
	}

	rows, err := r.db.Query(ctx,
		productListSelect+filterWhereData+`
		ORDER BY p.rating DESC, p.review_count DESC
		LIMIT $8 OFFSET $9`,
		userID, f.Search, f.Category, f.MinPrice, f.MaxPrice, f.MinRating, f.InStockOnly,
		pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items, err := scanListedProducts(rows)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *ProductRepo) GetByID(
	ctx context.Context,
	productID, userID string,
) (*product.ProductDetail, error) {
	var p product.ListedProduct
	err := r.db.QueryRow(ctx,
		productListSelect+`WHERE p.id = $2 AND p.deleted_at IS NULL`,
		userID, productID,
	).Scan(
		&p.ID, &p.Name, &p.Brand, &p.Category,
		&p.Price, &p.OriginalPrice, &p.Rating, &p.ReviewCount,
		&p.ImageURL, &p.VendorID, &p.Description,
		&p.IsTrending, &p.IsDiscounted, &p.IsBestSeller, &p.InStock,
		&p.Tags, &p.Badge, &p.Volume, &p.SkinType, &p.Ingredients,
		&p.ThemeColor, &p.AccentColor, &p.IsFavourited,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if p.Tags == nil {
		p.Tags = []string{}
	}

	reviews, err := r.reviewsByProductID(ctx, productID)
	if err != nil {
		return nil, err
	}

	return &product.ProductDetail{ListedProduct: p, Reviews: reviews}, nil
}

func (r *ProductRepo) reviewsByProductID(ctx context.Context, productID string) ([]product.ProductReview, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, author_name, rating, text, date
		 FROM product_reviews
		 WHERE product_id = $1
		 ORDER BY created_at DESC`,
		productID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviews []product.ProductReview
	for rows.Next() {
		var rv product.ProductReview
		if err := rows.Scan(&rv.ID, &rv.AuthorName, &rv.Rating, &rv.Text, &rv.Date); err != nil {
			return nil, err
		}
		reviews = append(reviews, rv)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if reviews == nil {
		reviews = []product.ProductReview{}
	}
	return reviews, nil
}

func (r *ProductRepo) GetTrending(ctx context.Context, userID string) ([]product.ListedProduct, error) {
	rows, err := r.db.Query(ctx,
		productListSelect+`
		WHERE p.deleted_at IS NULL AND p.is_trending = true
		ORDER BY p.rating DESC, p.review_count DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanListedProducts(rows)
}

func (r *ProductRepo) GetBestSellers(ctx context.Context, userID string) ([]product.ListedProduct, error) {
	rows, err := r.db.Query(ctx,
		productListSelect+`
		WHERE p.deleted_at IS NULL AND p.is_best_seller = true
		ORDER BY p.rating DESC, p.review_count DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanListedProducts(rows)
}

func (r *ProductRepo) FindTopByCategories(ctx context.Context, categories []string) (map[string]*product.Product, error) {
	if len(categories) == 0 {
		return map[string]*product.Product{}, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT DISTINCT ON (category) id, name, category
		FROM products
		WHERE category = ANY($1) AND deleted_at IS NULL AND in_stock = true
		ORDER BY category, rating DESC, review_count DESC`,
		categories,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]*product.Product)
	for rows.Next() {
		var p product.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Category); err != nil {
			return nil, err
		}
		cp := p
		result[string(p.Category)] = &cp
	}
	return result, rows.Err()
}

// scanListedProducts scans all rows from a productListSelect query into a slice.
func scanListedProducts(rows interface {
	Next() bool
	Scan(...any) error
	Err() error
}) ([]product.ListedProduct, error) {
	var items []product.ListedProduct
	for rows.Next() {
		var p product.ListedProduct
		if err := rows.Scan(
			&p.ID, &p.Name, &p.Brand, &p.Category,
			&p.Price, &p.OriginalPrice, &p.Rating, &p.ReviewCount,
			&p.ImageURL, &p.VendorID, &p.Description,
			&p.IsTrending, &p.IsDiscounted, &p.IsBestSeller, &p.InStock,
			&p.Tags, &p.Badge, &p.Volume, &p.SkinType, &p.Ingredients,
			&p.ThemeColor, &p.AccentColor, &p.IsFavourited,
		); err != nil {
			return nil, err
		}
		if p.Tags == nil {
			p.Tags = []string{}
		}
		items = append(items, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if items == nil {
		items = []product.ListedProduct{}
	}
	return items, nil
}
