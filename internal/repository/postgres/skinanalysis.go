package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pravakarpaudel/RuveraAi/internal/domain/skinanalysis"
	"github.com/pravakarpaudel/RuveraAi/pkg/uid"
)

type SkinAnalysisRepo struct {
	db *pgxpool.Pool
}

func NewSkinAnalysisRepo(db *pgxpool.Pool) *SkinAnalysisRepo {
	return &SkinAnalysisRepo{db: db}
}

func (r *SkinAnalysisRepo) GetLatestByUserID(ctx context.Context, userID string) (*skinanalysis.SkinAnalysis, error) {
	var a skinanalysis.SkinAnalysis
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, oiliness, hydration, sensitivity, acne_score,
		       pigmentation, wrinkle_score, skin_tone, confidence,
		       hydration_score, hydration_label, overall_health_score,
		       skin_type, concerns, analysed_at, created_at
		FROM skin_analyses
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`, userID).Scan(
		&a.ID, &a.UserID, &a.Oiliness, &a.Hydration, &a.Sensitivity, &a.AcneScore,
		&a.Pigmentation, &a.WrinkleScore, &a.SkinTone, &a.Confidence,
		&a.HydrationScore, &a.HydrationLabel, &a.OverallHealthScore,
		&a.SkinType, &a.Concerns, &a.AnalysedAt, &a.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &a, nil
}

func (r *SkinAnalysisRepo) GetRoutineByAnalysisID(ctx context.Context, analysisID string) (*skinanalysis.Routine, error) {
	rows, err := r.db.Query(ctx, `
		SELECT time_of_day, step_order, product_category, instruction,
		       product_name, product_id, generated_at
		FROM skin_analysis_routine_steps
		WHERE analysis_id = $1
		ORDER BY time_of_day, step_order
	`, analysisID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	routine := &skinanalysis.Routine{AnalysisID: analysisID}

	for rows.Next() {
		var step skinanalysis.RoutineStep
		var timeOfDay string
		var generatedAt time.Time
		if err := rows.Scan(
			&timeOfDay, &step.Order, &step.ProductCategory,
			&step.Instruction, &step.ProductName, &step.ProductID, &generatedAt,
		); err != nil {
			return nil, err
		}
		if routine.GeneratedAt.IsZero() {
			routine.GeneratedAt = generatedAt
		}
		switch timeOfDay {
		case "morning":
			routine.Morning = append(routine.Morning, step)
		case "evening":
			routine.Evening = append(routine.Evening, step)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if routine.Morning == nil {
		routine.Morning = []skinanalysis.RoutineStep{}
	}
	if routine.Evening == nil {
		routine.Evening = []skinanalysis.RoutineStep{}
	}

	return routine, nil
}

// CreateWithRoutine inserts the analysis and all routine steps atomically.
func (r *SkinAnalysisRepo) CreateWithRoutine(ctx context.Context, a *skinanalysis.SkinAnalysis, morning, evening []skinanalysis.RoutineStep) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	_, err = tx.Exec(ctx, `
		INSERT INTO skin_analyses (
			id, user_id, oiliness, hydration, sensitivity, acne_score,
			pigmentation, wrinkle_score, skin_tone, confidence,
			hydration_score, hydration_label, overall_health_score,
			skin_type, concerns, analysed_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
	`,
		a.ID, a.UserID, a.Oiliness, a.Hydration, a.Sensitivity, a.AcneScore,
		a.Pigmentation, a.WrinkleScore, a.SkinTone, a.Confidence,
		a.HydrationScore, a.HydrationLabel, a.OverallHealthScore,
		a.SkinType, a.Concerns, a.AnalysedAt,
	)
	if err != nil {
		return err
	}

	insertStep := func(steps []skinanalysis.RoutineStep, timeOfDay string) error {
		for _, step := range steps {
			_, err := tx.Exec(ctx, `
				INSERT INTO skin_analysis_routine_steps (
					id, analysis_id, time_of_day, step_order,
					product_category, instruction, product_name, product_id
				) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
			`,
				uid.New("rs"), a.ID, timeOfDay, step.Order,
				step.ProductCategory, step.Instruction, step.ProductName, step.ProductID,
			)
			if err != nil {
				return err
			}
		}
		return nil
	}

	if err := insertStep(morning, "morning"); err != nil {
		return err
	}
	if err := insertStep(evening, "evening"); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
