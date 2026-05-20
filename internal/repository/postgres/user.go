package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pravakarpaudel/RuveraAi/internal/domain/user"
)

type UserRepo struct {
	db *pgxpool.Pool
}

func NewUserRepo(db *pgxpool.Pool) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Create(ctx context.Context, u *user.User) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO users (id, email, display_name, role, password_hash, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, u.ID, u.Email, u.DisplayName, u.Role, u.PasswordHash, u.CreatedAt, u.UpdatedAt)
	return err
}

func (r *UserRepo) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, email, display_name, role, avatar_url, password_hash,
		       has_completed_onboarding, deleted_at, created_at, updated_at
		FROM users WHERE email = $1 AND deleted_at IS NULL
	`, email)
	return scanUser(row)
}

func (r *UserRepo) FindByID(ctx context.Context, id string) (*user.User, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, email, display_name, role, avatar_url, password_hash,
		       has_completed_onboarding, deleted_at, created_at, updated_at
		FROM users WHERE id = $1 AND deleted_at IS NULL
	`, id)
	return scanUser(row)
}

func scanUser(row pgx.Row) (*user.User, error) {
	var u user.User
	err := row.Scan(
		&u.ID, &u.Email, &u.DisplayName, &u.Role,
		&u.AvatarURL, &u.PasswordHash,
		&u.HasCompletedOnboarding, &u.DeletedAt,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}
