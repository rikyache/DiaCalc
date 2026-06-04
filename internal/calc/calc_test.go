package calc

import (
	"testing"

	"diacalc/internal/domain"
)

func TestNutritionForWeight(t *testing.T) {
	total := NutritionForWeight(60, 10, 2, nil, 150)
	if total.CarbsG != 90 {
		t.Fatalf("expected 90 carbs, got %v", total.CarbsG)
	}
}

func TestCalculateInsulin(t *testing.T) {
	glucose := 10.0
	result := CalculateInsulin(60, &glucose, domain.Settings{
		CarbRatioGPerUnit:             10,
		InsulinSensitivityMmolPerUnit: 2,
		TargetGlucoseMmolL:            6,
		DoseRoundingStep:              0.5,
	})
	if result.FoodUnits != 6 {
		t.Fatalf("expected 6 food units, got %v", result.FoodUnits)
	}
	if result.CorrectionUnits != 2 {
		t.Fatalf("expected 2 correction units, got %v", result.CorrectionUnits)
	}
	if result.TotalUnits != 8 {
		t.Fatalf("expected 8 total units, got %v", result.TotalUnits)
	}
}

func TestNegativeCorrectionNotSubtractedByDefault(t *testing.T) {
	glucose := 5.0
	result := CalculateInsulin(60, &glucose, domain.Settings{
		CarbRatioGPerUnit:             10,
		InsulinSensitivityMmolPerUnit: 2,
		TargetGlucoseMmolL:            6,
		DoseRoundingStep:              0.5,
	})
	if result.CorrectionUnits != -0.5 {
		t.Fatalf("expected -0.5 correction units, got %v", result.CorrectionUnits)
	}
	if result.TotalUnits != 6 {
		t.Fatalf("expected total to stay 6, got %v", result.TotalUnits)
	}
}

func TestRoundDose(t *testing.T) {
	if got := RoundDose(6.26, 0.5); got != 6.5 {
		t.Fatalf("expected 6.5, got %v", got)
	}
	if got := RoundDose(6.12, 0.25); got != 6.0 {
		t.Fatalf("expected 6.0, got %v", got)
	}
}

func TestCalculateProteinFatUnits(t *testing.T) {
	got := CalculateProteinFatUnits(20, 10)
	want := 1.7
	if got != want {
		t.Fatalf("expected %v protein-fat units, got %v", want, got)
	}
}

func TestCalculateProteinFatDoseUnits(t *testing.T) {
	got := CalculateProteinFatDoseUnits(1.7, 2)
	if got != 0.85 {
		t.Fatalf("expected 0.85 units, got %v", got)
	}
}
