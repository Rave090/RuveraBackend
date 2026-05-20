package product

import "time"

type Category string

const (
	CategoryCleanser    Category = "cleanser"
	CategoryMoisturizer Category = "moisturizer"
	CategorySerum       Category = "serum"
	CategorySunscreen   Category = "sunscreen"
	CategoryToner       Category = "toner"
	CategoryTreatment   Category = "treatment"
	CategoryEyeCare     Category = "eye-care"
	CategoryMask        Category = "mask"
	CategoryOther       Category = "other"
)

type Product struct {
	ID            string
	VendorID      string
	Name          string
	Brand         *string
	Description   *string
	Price         float64
	OriginalPrice *float64
	Currency      string
	Category      Category
	ImageURL      *string
	InStock       bool
	Rating        float64
	ReviewCount   int
	IsTrending    bool
	IsBestSeller  bool
	IsDiscounted  bool
	Tags          []string
	Badge         *string
	Volume        *string
	SkinType      *string
	Ingredients   *string
	ThemeColor    *string
	AccentColor   *string
	DeletedAt     *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// ProductReview is a user review returned only on the single-product endpoint.
type ProductReview struct {
	ID         string `json:"id"`
	AuthorName string `json:"authorName"`
	Rating     int    `json:"rating"`
	Text       string `json:"text"`
	Date       string `json:"date"`
}

// ListedProduct is the response shape for list, trending, and bestseller endpoints.
type ListedProduct struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Brand         *string  `json:"brand"`
	Category      Category `json:"category"`
	Price         float64  `json:"price"`
	OriginalPrice *float64 `json:"originalPrice,omitempty"`
	Rating        float64  `json:"rating"`
	ReviewCount   int      `json:"reviewCount"`
	ImageURL      *string  `json:"imageUrl"`
	VendorID      string   `json:"vendorId"`
	Description   *string  `json:"description"`
	IsTrending    bool     `json:"isTrending"`
	IsDiscounted  bool     `json:"isDiscounted"`
	IsBestSeller  bool     `json:"isBestSeller"`
	InStock       bool     `json:"inStock"`
	Tags          []string `json:"tags"`
	Badge         *string  `json:"badge,omitempty"`
	Volume        *string  `json:"volume,omitempty"`
	SkinType      *string  `json:"skinType,omitempty"`
	Ingredients   *string  `json:"ingredients,omitempty"`
	ThemeColor    *string  `json:"themeColor,omitempty"`
	AccentColor   *string  `json:"accentColor,omitempty"`
	IsFavourited  bool     `json:"isFavourited"`
}

// ProductDetail is returned by GET /products/:id — includes reviews.
type ProductDetail struct {
	ListedProduct
	Reviews []ProductReview `json:"reviews"`
}

// ListFilter holds optional query filters for the product list endpoint.
type ListFilter struct {
	Search      string
	Category    string
	MinPrice    *float64
	MaxPrice    *float64
	MinRating   *float64
	InStockOnly bool
}
