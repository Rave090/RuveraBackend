package service

import (
	"context"
	"log/slog"
	"math"
	"time"

	"github.com/pravakarpaudel/RuveraAi/internal/domain/product"
	"github.com/pravakarpaudel/RuveraAi/internal/domain/skinanalysis"
	"github.com/pravakarpaudel/RuveraAi/pkg/apierror"
	"github.com/pravakarpaudel/RuveraAi/pkg/uid"
)

// skinTypeCategories maps a skin type to the product categories most relevant
// for it. Used to compute "Matched" badges on the home screen product lists.
var skinTypeCategories = map[string][]string{
	"oily":        {"cleanser", "toner", "treatment", "sunscreen"},
	"dry":         {"moisturizer", "serum", "treatment"},
	"combination": {"cleanser", "toner", "moisturizer", "serum"},
	"normal":      {"sunscreen", "serum", "moisturizer"},
	"sensitive":   {"moisturizer", "treatment", "cleanser"},
}

// routineTemplate defines the ordered product categories for a skin type's
// morning and evening routines before concern-based adjustments.
type routineTemplate struct {
	morning []string
	evening []string
}

var routinesBySkinType = map[string]routineTemplate{
	"oily": {
		morning: []string{"cleanser", "toner", "sunscreen"},
		evening: []string{"cleanser", "toner", "moisturizer"},
	},
	"dry": {
		morning: []string{"cleanser", "serum", "moisturizer", "sunscreen"},
		evening: []string{"cleanser", "serum", "moisturizer"},
	},
	"combination": {
		morning: []string{"cleanser", "toner", "serum", "moisturizer", "sunscreen"},
		evening: []string{"cleanser", "toner", "serum", "moisturizer"},
	},
	"normal": {
		morning: []string{"cleanser", "serum", "moisturizer", "sunscreen"},
		evening: []string{"cleanser", "serum", "moisturizer"},
	},
	"sensitive": {
		morning: []string{"cleanser", "moisturizer", "sunscreen"},
		evening: []string{"cleanser", "moisturizer"},
	},
}

var morningInstructions = map[string]string{
	"cleanser":    "Cleanse your face with a gentle cleanser",
	"toner":       "Apply toner to balance your skin's pH",
	"serum":       "Apply serum to boost hydration and target concerns",
	"moisturizer": "Apply a lightweight moisturizer to lock in hydration",
	"sunscreen":   "Finish with SPF 30+ sunscreen as the last step",
	"treatment":   "Apply spot treatment to targeted areas",
}

var eveningInstructions = map[string]string{
	"cleanser":    "Double cleanse to remove sunscreen and daily impurities",
	"toner":       "Apply toner to prep skin for treatments",
	"serum":       "Apply treatment serum for overnight skin repair",
	"moisturizer": "Apply a nourishing moisturizer for overnight hydration",
	"treatment":   "Apply treatment for overnight acne control",
}

type SkinAnalysisService struct {
	repo        skinanalysis.Repository
	productRepo product.Repository
}

func NewSkinAnalysisService(repo skinanalysis.Repository, productRepo product.Repository) *SkinAnalysisService {
	return &SkinAnalysisService{repo: repo, productRepo: productRepo}
}

func (s *SkinAnalysisService) GetLatestSummary(ctx context.Context, userID string) (*skinanalysis.LatestSummary, error) {
	a, err := s.repo.GetLatestByUserID(ctx, userID)
	if err != nil {
		slog.Error("GetLatestSummary: repo.GetLatestByUserID", "userID", userID, "err", err)
		return nil, apierror.ServerError()
	}
	if a == nil {
		return nil, nil
	}
	return &skinanalysis.LatestSummary{
		ID:                 a.ID,
		AnalysedAt:         a.AnalysedAt,
		HydrationScore:     a.HydrationScore,
		HydrationLabel:     a.HydrationLabel,
		OverallHealthScore: a.OverallHealthScore,
		SkinType:           a.SkinType,
		Concerns:           a.Concerns,
		HasActiveAnalysis:  true,
	}, nil
}

func (s *SkinAnalysisService) GetLatestRoutine(ctx context.Context, userID string) (*skinanalysis.Routine, error) {
	a, err := s.repo.GetLatestByUserID(ctx, userID)
	if err != nil {
		slog.Error("GetLatestRoutine: repo.GetLatestByUserID", "userID", userID, "err", err)
		return nil, apierror.ServerError()
	}
	if a == nil {
		return nil, nil
	}

	routine, err := s.repo.GetRoutineByAnalysisID(ctx, a.ID)
	if err != nil {
		slog.Error("GetLatestRoutine: repo.GetRoutineByAnalysisID", "analysisID", a.ID, "err", err)
		return nil, apierror.ServerError()
	}
	if routine.GeneratedAt.IsZero() {
		routine.GeneratedAt = a.CreatedAt
	}
	return routine, nil
}

func (s *SkinAnalysisService) GetRecommendedCategories(ctx context.Context, userID string) ([]string, error) {
	a, err := s.repo.GetLatestByUserID(ctx, userID)
	if err != nil {
		slog.Error("GetRecommendedCategories: repo.GetLatestByUserID", "userID", userID, "err", err)
		return nil, apierror.ServerError()
	}
	if a == nil {
		return nil, nil
	}
	cats := skinTypeCategories[a.SkinType]
	if cats == nil {
		return nil, nil
	}
	result := make([]string, len(cats))
	copy(result, cats)
	return result, nil
}

// Submit stores a new analysis, generates a personalised routine, links
// in-stock products from the catalogue, and returns the summary.
func (s *SkinAnalysisService) Submit(ctx context.Context, userID string, req skinanalysis.SubmitRequest) (*skinanalysis.LatestSummary, error) {
	hydrationScore := int(math.Round(req.Hydration * 100))

	concerns := req.Concerns
	if concerns == nil {
		concerns = []string{}
	}

	analysedAt := req.AnalysedAt
	if analysedAt.IsZero() {
		analysedAt = time.Now()
	}

	var confidence *float64
	if req.Confidence > 0 {
		c := req.Confidence
		confidence = &c
	}

	a := &skinanalysis.SkinAnalysis{
		ID:                 uid.New("sa"),
		UserID:             userID,
		Oiliness:           req.Oiliness,
		Hydration:          req.Hydration,
		Sensitivity:        req.Sensitivity,
		AcneScore:          req.AcneScore,
		Pigmentation:       req.Pigmentation,
		WrinkleScore:       req.WrinkleScore,
		SkinTone:           "unknown",
		Confidence:         confidence,
		HydrationScore:     hydrationScore,
		HydrationLabel:     hydrationLabel(hydrationScore),
		OverallHealthScore: overallHealthScore(req),
		SkinType:           req.SkinType,
		Concerns:           concerns,
		AnalysedAt:         analysedAt,
	}

	morningCats, eveningCats := buildRoutineCategories(req.SkinType, concerns)
	allCats := uniqueCategories(append(morningCats, eveningCats...))

	linkedProducts, err := s.productRepo.FindTopByCategories(ctx, allCats)
	if err != nil {
		slog.Error("Submit: productRepo.FindTopByCategories", "userID", userID, "categories", allCats, "err", err)
		return nil, apierror.ServerError()
	}

	morning := catsToSteps(morningCats, morningInstructions, linkedProducts)
	evening := catsToSteps(eveningCats, eveningInstructions, linkedProducts)

	if err := s.repo.CreateWithRoutine(ctx, a, morning, evening); err != nil {
		slog.Error("Submit: repo.CreateWithRoutine", "userID", userID, "analysisID", a.ID, "err", err)
		return nil, apierror.ServerError()
	}

	return &skinanalysis.LatestSummary{
		ID:                 a.ID,
		AnalysedAt:         a.AnalysedAt,
		HydrationScore:     a.HydrationScore,
		HydrationLabel:     a.HydrationLabel,
		OverallHealthScore: a.OverallHealthScore,
		SkinType:           a.SkinType,
		Concerns:           a.Concerns,
		HasActiveAnalysis:  true,
	}, nil
}

// --- scoring helpers ---

func hydrationLabel(score int) string {
	switch {
	case score >= 80:
		return "Excellent"
	case score >= 60:
		return "Good"
	case score >= 40:
		return "Moderate"
	default:
		return "Low"
	}
}

// overallHealthScore weights hydration and low-acne most heavily, with smaller
// penalties for oiliness, sensitivity, and pigmentation. Range: 0–100.
func overallHealthScore(r skinanalysis.SubmitRequest) int {
	raw := r.Hydration*0.35 +
		(1-r.AcneScore)*0.30 +
		(1-r.Oiliness)*0.15 +
		(1-r.Sensitivity)*0.10 +
		(1-r.Pigmentation)*0.10
	return int(math.Round(raw * 100))
}

// --- routine generation helpers ---

// buildRoutineCategories returns ordered product-category lists for morning and
// evening, starting from the skin-type template and inserting extras for each
// active concern.
func buildRoutineCategories(skinType string, concerns []string) (morning, evening []string) {
	tmpl, ok := routinesBySkinType[skinType]
	if !ok {
		tmpl = routinesBySkinType["normal"]
	}
	morning = make([]string, len(tmpl.morning))
	copy(morning, tmpl.morning)
	evening = make([]string, len(tmpl.evening))
	copy(evening, tmpl.evening)

	hasCat := func(cats []string, cat string) bool {
		for _, c := range cats {
			if c == cat {
				return true
			}
		}
		return false
	}

	for _, concern := range concerns {
		switch concern {
		case "acne":
			if !hasCat(morning, "treatment") {
				morning = insertBefore(morning, "treatment", "sunscreen", "moisturizer")
			}
			if !hasCat(evening, "treatment") {
				evening = insertBefore(evening, "treatment", "moisturizer")
			}
		case "hyperpigmentation":
			if !hasCat(morning, "serum") {
				morning = insertAfter(morning, "serum", "toner", "cleanser")
			}
			if !hasCat(evening, "serum") {
				evening = insertAfter(evening, "serum", "toner", "cleanser")
			}
		}
	}
	return morning, evening
}

func insertBefore(cats []string, newCat string, targets ...string) []string {
	for _, target := range targets {
		for i, c := range cats {
			if c == target {
				out := make([]string, 0, len(cats)+1)
				out = append(out, cats[:i]...)
				out = append(out, newCat)
				out = append(out, cats[i:]...)
				return out
			}
		}
	}
	return append(cats, newCat)
}

func insertAfter(cats []string, newCat string, targets ...string) []string {
	for _, target := range targets {
		for i, c := range cats {
			if c == target {
				out := make([]string, 0, len(cats)+1)
				out = append(out, cats[:i+1]...)
				out = append(out, newCat)
				out = append(out, cats[i+1:]...)
				return out
			}
		}
	}
	return append(cats, newCat)
}

func catsToSteps(cats []string, instructions map[string]string, products map[string]*product.Product) []skinanalysis.RoutineStep {
	steps := make([]skinanalysis.RoutineStep, 0, len(cats))
	for i, cat := range cats {
		step := skinanalysis.RoutineStep{
			Order:           i + 1,
			ProductCategory: cat,
			Instruction:     instructions[cat],
		}
		if p, ok := products[cat]; ok {
			name := p.Name
			id := p.ID
			step.ProductName = &name
			step.ProductID = &id
		}
		steps = append(steps, step)
	}
	return steps
}

func uniqueCategories(cats []string) []string {
	seen := make(map[string]bool, len(cats))
	out := make([]string, 0, len(cats))
	for _, c := range cats {
		if !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	return out
}
