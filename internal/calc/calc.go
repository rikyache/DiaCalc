package calc

import (
	"math"

	"diabet/internal/domain"
)

type NutritionTotal struct {
	CarbsG   float64  `json:"carbsG"`
	ProteinG float64  `json:"proteinG"`
	FatG     float64  `json:"fatG"`
	Kcal     *float64 `json:"kcal"`
}

type InsulinResult struct {
	FoodUnits            float64  `json:"foodUnits"`
	ProteinFatUnits      *float64 `json:"proteinFatUnits"`
	ProteinFatDoseUnits  *float64 `json:"proteinFatDoseUnits"`
	CorrectionUnits      float64  `json:"correctionUnits"`
	TotalRawUnits        float64  `json:"totalRawUnits"`
	TotalUnits           float64  `json:"totalUnits"`
	BreadUnits           *float64 `json:"breadUnits"`
}

func NutritionForWeight(carbsPer100g, proteinPer100g, fatPer100g float64, kcalPer100g *float64, weightG float64) NutritionTotal {
	factor := weightG / 100
	total := NutritionTotal{
		CarbsG:   carbsPer100g * factor,
		ProteinG: proteinPer100g * factor,
		FatG:     fatPer100g * factor,
	}
	if kcalPer100g != nil {
		kcal := *kcalPer100g * factor
		total.Kcal = &kcal
	}
	return total
}

func SumNutrition(items []domain.MealItem) NutritionTotal {
	var total NutritionTotal
	var kcal float64
	var hasKcal bool
	for _, item := range items {
		n := NutritionForWeight(
			item.CarbsPer100gSnapshot,
			item.ProteinPer100gSnapshot,
			item.FatPer100gSnapshot,
			item.KcalPer100gSnapshot,
			item.WeightG,
		)
		total.CarbsG += n.CarbsG
		total.ProteinG += n.ProteinG
		total.FatG += n.FatG
		if n.Kcal != nil {
			kcal += *n.Kcal
			hasKcal = true
		}
	}
	if hasKcal {
		total.Kcal = &kcal
	}
	return total
}

func CalculateInsulin(totalCarbsG float64, glucoseBefore *float64, settings domain.Settings) InsulinResult {
	var result InsulinResult
	if settings.CarbRatioGPerUnit > 0 {
		result.FoodUnits = totalCarbsG / settings.CarbRatioGPerUnit
	}
	if glucoseBefore != nil && settings.InsulinSensitivityMmolPerUnit > 0 {
		result.CorrectionUnits = (*glucoseBefore - settings.TargetGlucoseMmolL) / settings.InsulinSensitivityMmolPerUnit
	}

	correctionForTotal := result.CorrectionUnits
	if correctionForTotal < 0 && !settings.SubtractNegativeCorrectionAuto {
		correctionForTotal = 0
	}
	result.TotalRawUnits = result.FoodUnits + correctionForTotal
	result.TotalUnits = RoundDose(result.TotalRawUnits, settings.DoseRoundingStep)

	if settings.EnableBreadUnits && settings.CarbsPerBreadUnit > 0 {
		bu := totalCarbsG / settings.CarbsPerBreadUnit
		result.BreadUnits = &bu
	}
	return result
}

func CalculateProteinFatUnits(proteinG, fatG float64) float64 {
	return (proteinG*4 + fatG*9) / 100
}

func CalculateProteinFatDoseUnits(proteinFatUnits, proteinFatUnitsPerInsulinUnit float64) float64 {
	if proteinFatUnitsPerInsulinUnit <= 0 {
		return 0
	}
	return proteinFatUnits / proteinFatUnitsPerInsulinUnit
}

func RoundDose(units, step float64) float64 {
	if step <= 0 {
		return units
	}
	return math.Round(units/step) * step
}
