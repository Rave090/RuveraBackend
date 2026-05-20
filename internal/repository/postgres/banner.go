package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pravakarpaudel/RuveraAi/internal/domain/banner"
)

type BannerRepo struct {
	db *pgxpool.Pool
}

func NewBannerRepo(db *pgxpool.Pool) *BannerRepo {
	return &BannerRepo{db: db}
}

func (r *BannerRepo) GetActive(ctx context.Context) ([]banner.Banner, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, image_url, title, subtitle, cta_label, cta_route,
		       expires_at, is_active, created_at, updated_at
		FROM banners
		WHERE is_active = true
		  AND (expires_at IS NULL OR expires_at > NOW())
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []banner.Banner
	for rows.Next() {
		var b banner.Banner
		if err := rows.Scan(
			&b.ID, &b.ImageURL, &b.Title, &b.Subtitle, &b.CtaLabel, &b.CtaRoute,
			&b.ExpiresAt, &b.IsActive, &b.CreatedAt, &b.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, b)
	}
	return items, rows.Err()
}
