package service

import (
	"context"

	"github.com/pravakarpaudel/RuveraAi/internal/domain/product"
	"github.com/pravakarpaudel/RuveraAi/pkg/apierror"
	"github.com/pravakarpaudel/RuveraAi/pkg/pagination"
)

type ProductService struct {
	repo product.Repository
}

func NewProductService(repo product.Repository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) List(
	ctx context.Context,
	userID string,
	f product.ListFilter,
	recommendedCategories []product.Category,
	q pagination.Query,
) (pagination.Page[product.ListedProduct], error) {
	matched := categorySet(recommendedCategories)

	items, total, err := s.repo.List(ctx, userID, f, q.Page, q.PageSize)
	if err != nil {
		return pagination.Page[product.ListedProduct]{}, apierror.ServerError()
	}

	for i := range items {
		if matched[items[i].Category] {
			badge := "Matched"
			items[i].Badge = &badge
		}
		// Otherwise keep the badge already set by the DB (admin-curated) or nil.
	}

	return pagination.New(items, total, q.Page, q.PageSize), nil
}

func (s *ProductService) GetByID(
	ctx context.Context,
	userID, productID string,
) (*product.ProductDetail, error) {
	detail, err := s.repo.GetByID(ctx, productID, userID)
	if err != nil {
		return nil, apierror.ServerError()
	}
	if detail == nil {
		return nil, apierror.NotFound("Product")
	}
	return detail, nil
}

func (s *ProductService) GetTrending(
	ctx context.Context,
	userID string,
	recommendedCategories []product.Category,
) ([]product.ListedProduct, error) {
	matched := categorySet(recommendedCategories)

	items, err := s.repo.GetTrending(ctx, userID)
	if err != nil {
		return nil, apierror.ServerError()
	}

	for i := range items {
		var badge string
		if matched[items[i].Category] {
			badge = "Matched"
		} else {
			badge = "Trending"
		}
		items[i].Badge = &badge
	}
	return items, nil
}

func (s *ProductService) GetBestSellers(
	ctx context.Context,
	userID string,
) ([]product.ListedProduct, error) {
	items, err := s.repo.GetBestSellers(ctx, userID)
	if err != nil {
		return nil, apierror.ServerError()
	}

	for i := range items {
		var badge string
		if items[i].Rating >= 4.5 {
			badge = "Top Rated"
		} else {
			badge = "Bestseller"
		}
		items[i].Badge = &badge
	}
	return items, nil
}

func categorySet(cats []product.Category) map[product.Category]bool {
	m := make(map[product.Category]bool, len(cats))
	for _, c := range cats {
		m[c] = true
	}
	return m
}
