package service

import (
	"errors"
	"strings"
	"time"

	"diabet/internal/calc"
	"diabet/internal/domain"
)

type ProductRepository interface {
	List(query string) ([]domain.Product, error)
	Save(product domain.Product) error
	Delete(id string) error
}

type DishRepository interface {
	List(query string) ([]domain.Dish, error)
	Save(dish domain.Dish) error
	Delete(id string) error
}

type SettingsRepository interface {
	Get() (domain.Settings, error)
	Save(settings domain.Settings) error
}

type MealRepository interface {
	Save(meal domain.Meal) error
	List(limit int) ([]domain.Meal, error)
	Delete(id string) error
}

type Service struct {
	Products ProductRepository
	Dishes   DishRepository
	Settings SettingsRepository
	Meals    MealRepository
}

func New(products ProductRepository, dishes DishRepository, settings SettingsRepository, meals MealRepository) *Service {
	return &Service{Products: products, Dishes: dishes, Settings: settings, Meals: meals}
}

func (s *Service) SaveProduct(p domain.Product) (domain.Product, error) {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return p, errors.New("product name is required")
	}
	if p.CarbsPer100g < 0 || p.ProteinPer100g < 0 || p.FatPer100g < 0 {
		return p, errors.New("nutrition values cannot be negative")
	}
	if p.ID == "" {
		p.ID = newID("prd")
	}
	err := s.Products.Save(p)
	return p, err
}

func (s *Service) SaveDish(d domain.Dish) (domain.Dish, error) {
	d.Name = strings.TrimSpace(d.Name)
	if d.Name == "" {
		return d, errors.New("dish name is required")
	}
	if d.ID == "" {
		d.ID = newID("dsh")
	}
	if d.Mode == "" {
		d.Mode = "manual"
	}
	if d.TotalWeightG <= 0 {
		d.TotalWeightG = 100
	}
	err := s.Dishes.Save(d)
	return d, err
}

func (s *Service) SaveSettings(settings domain.Settings) (domain.Settings, error) {
	if settings.CarbRatioGPerUnit <= 0 {
		return settings, errors.New("ICR must be greater than zero")
	}
	if settings.InsulinSensitivityMmolPerUnit <= 0 {
		return settings, errors.New("ISF must be greater than zero")
	}
	if settings.TargetGlucoseMmolL <= 0 {
		return settings, errors.New("target glucose must be greater than zero")
	}
	if settings.DoseRoundingStep <= 0 {
		return settings, errors.New("rounding step must be greater than zero")
	}
	if settings.CarbsPerBreadUnit <= 0 {
		return settings, errors.New("carbs per bread unit must be greater than zero")
	}
	if settings.EnableProteinFatUnits && settings.ProteinFatUnitsPerInsulinUnit <= 0 {
		return settings, errors.New("protein-fat units coefficient must be greater than zero")
	}
	return settings, s.Settings.Save(settings)
}

type CalculateMealRequest struct {
	Items              []domain.MealItem `json:"items"`
	GlucoseBeforeMmolL *float64          `json:"glucoseBeforeMmolL"`
	Notes              string            `json:"notes"`
}

func (s *Service) CalculateMeal(req CalculateMealRequest) (domain.Meal, error) {
	if len(req.Items) == 0 {
		return domain.Meal{}, errors.New("meal has no items")
	}
	for _, item := range req.Items {
		if item.WeightG <= 0 {
			return domain.Meal{}, errors.New("item weight must be greater than zero")
		}
	}
	settings, err := s.Settings.Get()
	if err != nil {
		return domain.Meal{}, err
	}
	nutrition := calc.SumNutrition(req.Items)
	insulin := calc.CalculateInsulin(nutrition.CarbsG, req.GlucoseBeforeMmolL, settings)
	var proteinFatUnits *float64
	var proteinFatInsulin *float64
	if settings.EnableProteinFatUnits {
		pfu := calc.CalculateProteinFatUnits(nutrition.ProteinG, nutrition.FatG)
		dose := calc.CalculateProteinFatDoseUnits(pfu, settings.ProteinFatUnitsPerInsulinUnit)
		proteinFatUnits = &pfu
		proteinFatInsulin = &dose
	}
	target := settings.TargetGlucoseMmolL
	return domain.Meal{
		EatenAt:                time.Now(),
		Items:                  req.Items,
		GlucoseBeforeMmolL:     req.GlucoseBeforeMmolL,
		TargetGlucoseMmolL:     &target,
		TotalCarbsG:            nutrition.CarbsG,
		TotalProteinG:          nutrition.ProteinG,
		TotalFatG:              nutrition.FatG,
		TotalKcal:              nutrition.Kcal,
		BreadUnits:             insulin.BreadUnits,
		ProteinFatUnits:        proteinFatUnits,
		InsulinFoodUnits:       insulin.FoodUnits,
		InsulinProteinFatUnits: proteinFatInsulin,
		InsulinCorrectionUnits: insulin.CorrectionUnits,
		InsulinTotalRawUnits:   insulin.TotalRawUnits,
		InsulinTotalUnits:      insulin.TotalUnits,
		Notes:                  req.Notes,
	}, nil
}

func (s *Service) SaveMeal(req CalculateMealRequest) (domain.Meal, error) {
	meal, err := s.CalculateMeal(req)
	if err != nil {
		return meal, err
	}
	meal.ID = newID("meal")
	for i := range meal.Items {
		if meal.Items[i].ID == "" {
			meal.Items[i].ID = newID("mit")
		}
		meal.Items[i].MealID = meal.ID
	}
	return meal, s.Meals.Save(meal)
}

func newID(prefix string) string {
	return prefix + "_" + time.Now().UTC().Format("20060102150405.000000000")
}
