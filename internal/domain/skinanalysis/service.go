package skinanalysis

import "context"

type Service interface {
	GetLatestSummary(ctx context.Context, userID string) (*LatestSummary, error)
	GetLatestRoutine(ctx context.Context, userID string) (*Routine, error)
	// GetRecommendedCategories returns product categories suited to the user's
	// latest skin analysis. Returns nil if no analysis exists.
	GetRecommendedCategories(ctx context.Context, userID string) ([]string, error)
	// Submit stores a new skin analysis from the device's on-device ML pipeline,
	// generates a personalised routine, links in-stock products, and returns the summary.
	Submit(ctx context.Context, userID string, req SubmitRequest) (*LatestSummary, error)
}
