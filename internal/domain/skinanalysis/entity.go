package skinanalysis

import "time"

type SkinAnalysis struct {
	ID                 string
	UserID             string
	Oiliness           float64
	Hydration          float64
	Sensitivity        float64
	AcneScore          float64
	Pigmentation       float64
	WrinkleScore       float64
	SkinTone           string
	Confidence         *float64
	HydrationScore     int
	HydrationLabel     string
	OverallHealthScore int
	SkinType           string
	Concerns           []string
	AnalysedAt         time.Time
	CreatedAt          time.Time
}

type LatestSummary struct {
	ID                 string    `json:"id"`
	AnalysedAt         time.Time `json:"analysedAt"`
	HydrationScore     int       `json:"hydrationScore"`
	HydrationLabel     string    `json:"hydrationLabel"`
	OverallHealthScore int       `json:"overallHealthScore"`
	SkinType           string    `json:"skinType"`
	Concerns           []string  `json:"concerns"`
	HasActiveAnalysis  bool      `json:"hasActiveAnalysis"`
}

type RoutineStep struct {
	Order           int     `json:"order"`
	ProductCategory string  `json:"productCategory"`
	Instruction     string  `json:"instruction"`
	ProductName     *string `json:"productName"`
	ProductID       *string `json:"productId"`
}

type Routine struct {
	AnalysisID  string        `json:"analysisId"`
	Morning     []RoutineStep `json:"morning"`
	Evening     []RoutineStep `json:"evening"`
	GeneratedAt time.Time     `json:"generatedAt"`
}

// SubmitRequest is the payload from the mobile app's on-device ML pipeline.
// Raw scores are in the [0, 1] range. No image data is ever sent.
type SubmitRequest struct {
	SkinType     string    `json:"skinType"     binding:"required,oneof=normal dry oily combination sensitive"`
	Concerns     []string  `json:"concerns"`
	Oiliness     float64   `json:"oiliness"     binding:"min=0,max=1"`
	Hydration    float64   `json:"hydration"    binding:"min=0,max=1"`
	Sensitivity  float64   `json:"sensitivity"  binding:"min=0,max=1"`
	AcneScore    float64   `json:"acneScore"    binding:"min=0,max=1"`
	Pigmentation float64   `json:"pigmentation" binding:"min=0,max=1"`
	WrinkleScore float64   `json:"wrinkleScore" binding:"min=0,max=1"`
	Confidence   float64   `json:"confidence"   binding:"min=0,max=1"`
	AnalysedAt   time.Time `json:"analysedAt"   binding:"required"`
}
