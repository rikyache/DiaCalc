package storage

import (
	"database/sql"
	"time"

	"diacalc/internal/domain"
)

type MealRepo struct {
	db *sql.DB
}

func NewMealRepo(db *sql.DB) *MealRepo {
	return &MealRepo{db: db}
}

func (r *MealRepo) Save(meal domain.Meal) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := time.Now().Format(time.RFC3339)
	_, err = tx.Exec(`
INSERT INTO meals (id,eaten_at,glucose_before_mmol_l,target_glucose_mmol_l,total_carbs_g,total_protein_g,total_fat_g,total_kcal,bread_units,protein_fat_units,insulin_food_units,insulin_protein_fat_units,insulin_correction_units,insulin_total_units,insulin_total_raw_units,insulin_actual_units,notes,created_at,updated_at)
VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		meal.ID,
		meal.EatenAt.Format(time.RFC3339),
		nullableFloat(meal.GlucoseBeforeMmolL),
		nullableFloat(meal.TargetGlucoseMmolL),
		meal.TotalCarbsG,
		meal.TotalProteinG,
		meal.TotalFatG,
		nullableFloat(meal.TotalKcal),
		nullableFloat(meal.BreadUnits),
		nullableFloat(meal.ProteinFatUnits),
		meal.InsulinFoodUnits,
		nullableFloat(meal.InsulinProteinFatUnits),
		meal.InsulinCorrectionUnits,
		meal.InsulinTotalUnits,
		meal.InsulinTotalRawUnits,
		nullableFloat(meal.InsulinActualUnits),
		meal.Notes,
		now,
		now,
	)
	if err != nil {
		return err
	}

	for _, item := range meal.Items {
		_, err = tx.Exec(`
INSERT INTO meal_items (id,meal_id,source_type,source_id,name_snapshot,weight_g,carbs_per_100g_snapshot,protein_per_100g_snapshot,fat_per_100g_snapshot,kcal_per_100g_snapshot)
VALUES (?,?,?,?,?,?,?,?,?,?)`,
			item.ID,
			meal.ID,
			item.SourceType,
			item.SourceID,
			item.NameSnapshot,
			item.WeightG,
			item.CarbsPer100gSnapshot,
			item.ProteinPer100gSnapshot,
			item.FatPer100gSnapshot,
			nullableFloat(item.KcalPer100gSnapshot),
		)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *MealRepo) List(limit int) ([]domain.Meal, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := r.db.Query(`SELECT id,eaten_at,glucose_before_mmol_l,target_glucose_mmol_l,total_carbs_g,total_protein_g,total_fat_g,total_kcal,bread_units,protein_fat_units,insulin_food_units,insulin_protein_fat_units,insulin_correction_units,insulin_total_units,insulin_total_raw_units,insulin_actual_units,notes,created_at,updated_at FROM meals ORDER BY eaten_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var meals []domain.Meal
	for rows.Next() {
		meal, err := scanMeal(rows)
		if err != nil {
			return nil, err
		}
		items, err := r.items(meal.ID)
		if err != nil {
			return nil, err
		}
		meal.Items = items
		meals = append(meals, meal)
	}
	return meals, rows.Err()
}

func (r *MealRepo) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM meals WHERE id=?`, id)
	return err
}

func scanMeal(rows *sql.Rows) (domain.Meal, error) {
	var meal domain.Meal
	var eatenAt, created, updated string
	var glucose, target, kcal, bu, bju, bjuInsulin, actual sql.NullFloat64
	err := rows.Scan(&meal.ID, &eatenAt, &glucose, &target, &meal.TotalCarbsG, &meal.TotalProteinG, &meal.TotalFatG, &kcal, &bu, &bju, &meal.InsulinFoodUnits, &bjuInsulin, &meal.InsulinCorrectionUnits, &meal.InsulinTotalUnits, &meal.InsulinTotalRawUnits, &actual, &meal.Notes, &created, &updated)
	if err != nil {
		return meal, err
	}
	meal.EatenAt = parseTime(eatenAt)
	meal.GlucoseBeforeMmolL = scanNullableFloat(glucose)
	meal.TargetGlucoseMmolL = scanNullableFloat(target)
	meal.TotalKcal = scanNullableFloat(kcal)
	meal.BreadUnits = scanNullableFloat(bu)
	meal.ProteinFatUnits = scanNullableFloat(bju)
	meal.InsulinProteinFatUnits = scanNullableFloat(bjuInsulin)
	meal.InsulinActualUnits = scanNullableFloat(actual)
	meal.CreatedAt = parseTime(created)
	meal.UpdatedAt = parseTime(updated)
	return meal, nil
}

func (r *MealRepo) items(mealID string) ([]domain.MealItem, error) {
	rows, err := r.db.Query(`SELECT id,meal_id,source_type,source_id,name_snapshot,weight_g,carbs_per_100g_snapshot,protein_per_100g_snapshot,fat_per_100g_snapshot,kcal_per_100g_snapshot FROM meal_items WHERE meal_id=? ORDER BY rowid`, mealID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []domain.MealItem
	for rows.Next() {
		var item domain.MealItem
		var kcal sql.NullFloat64
		if err := rows.Scan(&item.ID, &item.MealID, &item.SourceType, &item.SourceID, &item.NameSnapshot, &item.WeightG, &item.CarbsPer100gSnapshot, &item.ProteinPer100gSnapshot, &item.FatPer100gSnapshot, &kcal); err != nil {
			return nil, err
		}
		item.KcalPer100gSnapshot = scanNullableFloat(kcal)
		items = append(items, item)
	}
	return items, rows.Err()
}
