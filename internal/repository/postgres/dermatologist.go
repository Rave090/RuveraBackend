package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pravakarpaudel/RuveraAi/internal/domain/dermatologist"
)

type DermatologistRepo struct {
	db *pgxpool.Pool
}

func NewDermatologistRepo(db *pgxpool.Pool) *DermatologistRepo {
	return &DermatologistRepo{db: db}
}

func (r *DermatologistRepo) GetFeatured(ctx context.Context, limit int) ([]dermatologist.Dermatologist, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, specialization, rating, review_count,
		       avatar_url, is_online, years_experience, consultation_fee, currency,
		       deleted_at, created_at, updated_at
		FROM dermatologists
		WHERE deleted_at IS NULL
		ORDER BY rating DESC, review_count DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []dermatologist.Dermatologist
	for rows.Next() {
		var d dermatologist.Dermatologist
		if err := rows.Scan(
			&d.ID, &d.Name, &d.Specialization, &d.Rating, &d.ReviewCount,
			&d.AvatarURL, &d.IsOnline, &d.YearsExperience, &d.ConsultationFee, &d.Currency,
			&d.DeletedAt, &d.CreatedAt, &d.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, d)
	}
	return items, rows.Err()
}
