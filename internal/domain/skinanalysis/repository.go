package skinanalysis

import "context"

type Repository interface {
	GetLatestByUserID(ctx context.Context, userID string) (*SkinAnalysis, error)
	GetRoutineByAnalysisID(ctx context.Context, analysisID string) (*Routine, error)
	// CreateWithRoutine inserts the analysis and its morning/evening routine steps
	// atomically in a single transaction.
	CreateWithRoutine(ctx context.Context, a *SkinAnalysis, morning, evening []RoutineStep) error
}
