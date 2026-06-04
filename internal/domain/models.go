package domain

import "time"

type Product struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Brand          string    `json:"brand"`
	Category       string    `json:"category"`
	CarbsPer100g   float64   `json:"carbsPer100g"`
	ProteinPer100g float64   `json:"proteinPer100g"`
	FatPer100g     float64   `json:"fatPer100g"`
	KcalPer100g    *float64  `json:"kcalPer100g"`
	Notes          string    `json:"notes"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type Dish struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Category       string    `json:"category"`
	Mode           string    `json:"mode"`
	TotalWeightG   float64   `json:"totalWeightG"`
	CarbsPer100g   float64   `json:"carbsPer100g"`
	ProteinPer100g float64   `json:"proteinPer100g"`
	FatPer100g     float64   `json:"fatPer100g"`
	KcalPer100g    *float64  `json:"kcalPer100g"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type Settings struct {
	CarbRatioGPerUnit              float64 `json:"carbRatioGPerUnit"`
	InsulinSensitivityMmolPerUnit  float64 `json:"insulinSensitivityMmolPerUnit"`
	TargetGlucoseMmolL             float64 `json:"targetGlucoseMmolL"`
	DoseRoundingStep               float64 `json:"doseRoundingStep"`
	CarbsPerBreadUnit              float64 `json:"carbsPerBreadUnit"`
	EnableBreadUnits               bool    `json:"enableBreadUnits"`
	EnableProteinFatUnits          bool    `json:"enableProteinFatUnits"`
	ProteinFatUnitsPerInsulinUnit  float64 `json:"proteinFatUnitsPerInsulinUnit"`
	SubtractNegativeCorrectionAuto bool    `json:"subtractNegativeCorrectionAuto"`
}

type MealItem struct {
	ID                     string   `json:"id"`
	MealID                 string   `json:"mealId"`
	SourceType             string   `json:"sourceType"`
	SourceID               string   `json:"sourceId"`
	NameSnapshot           string   `json:"nameSnapshot"`
	WeightG                float64  `json:"weightG"`
	CarbsPer100gSnapshot   float64  `json:"carbsPer100gSnapshot"`
	ProteinPer100gSnapshot float64  `json:"proteinPer100gSnapshot"`
	FatPer100gSnapshot     float64  `json:"fatPer100gSnapshot"`
	KcalPer100gSnapshot    *float64 `json:"kcalPer100gSnapshot"`
}

type Meal struct {
	ID                       string     `json:"id"`
	EatenAt                  time.Time  `json:"eatenAt"`
	Items                    []MealItem `json:"items"`
	GlucoseBeforeMmolL       *float64   `json:"glucoseBeforeMmolL"`
	TargetGlucoseMmolL       *float64   `json:"targetGlucoseMmolL"`
	TotalCarbsG              float64    `json:"totalCarbsG"`
	TotalProteinG            float64    `json:"totalProteinG"`
	TotalFatG                float64    `json:"totalFatG"`
	TotalKcal                *float64   `json:"totalKcal"`
	BreadUnits               *float64   `json:"breadUnits"`
	ProteinFatUnits          *float64   `json:"proteinFatUnits"`
	InsulinFoodUnits         float64    `json:"insulinFoodUnits"`
	InsulinProteinFatUnits   *float64   `json:"insulinProteinFatUnits"`
	InsulinCorrectionUnits   float64    `json:"insulinCorrectionUnits"`
	InsulinTotalUnits        float64    `json:"insulinTotalUnits"`
	InsulinTotalRawUnits     float64    `json:"insulinTotalRawUnits"`
	InsulinActualUnits       *float64   `json:"insulinActualUnits"`
	Notes                    string     `json:"notes"`
	CreatedAt                time.Time  `json:"createdAt"`
	UpdatedAt                time.Time  `json:"updatedAt"`
}
