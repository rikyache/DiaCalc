package storage

import (
	"database/sql"
	"strings"
	"time"

	"diacalc/internal/domain"
)

type DishRepo struct {
	db *sql.DB
}

func NewDishRepo(db *sql.DB) *DishRepo {
	return &DishRepo{db: db}
}

func (r *DishRepo) List(query string) ([]domain.Dish, error) {
	var rows *sql.Rows
	var err error
	if strings.TrimSpace(query) == "" {
		rows, err = r.db.Query(`SELECT id,name,category,mode,total_weight_g,carbs_per_100g,protein_per_100g,fat_per_100g,kcal_per_100g,created_at,updated_at FROM dishes WHERE deleted_at IS NULL ORDER BY name`)
	} else {
		like := "%" + strings.ToLower(strings.TrimSpace(query)) + "%"
		rows, err = r.db.Query(`SELECT id,name,category,mode,total_weight_g,carbs_per_100g,protein_per_100g,fat_per_100g,kcal_per_100g,created_at,updated_at FROM dishes WHERE deleted_at IS NULL AND (lower(name) LIKE ? OR lower(category) LIKE ?) ORDER BY name`, like, like)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dishes []domain.Dish
	for rows.Next() {
		var d domain.Dish
		var kcal sql.NullFloat64
		var created, updated string
		if err := rows.Scan(&d.ID, &d.Name, &d.Category, &d.Mode, &d.TotalWeightG, &d.CarbsPer100g, &d.ProteinPer100g, &d.FatPer100g, &kcal, &created, &updated); err != nil {
			return nil, err
		}
		d.KcalPer100g = scanNullableFloat(kcal)
		d.CreatedAt = parseTime(created)
		d.UpdatedAt = parseTime(updated)
		dishes = append(dishes, d)
	}
	return dishes, rows.Err()
}

func (r *DishRepo) Save(d domain.Dish) error {
	now := time.Now().Format(time.RFC3339)
	if d.Mode == "" {
		d.Mode = "manual"
	}
	if d.TotalWeightG <= 0 {
		d.TotalWeightG = 100
	}
	_, err := r.db.Exec(`
INSERT INTO dishes (id,name,category,mode,total_weight_g,carbs_per_100g,protein_per_100g,fat_per_100g,kcal_per_100g,created_at,updated_at)
VALUES (?,?,?,?,?,?,?,?,?,?,?)
ON CONFLICT(id) DO UPDATE SET
name=excluded.name, category=excluded.category, mode=excluded.mode,
total_weight_g=excluded.total_weight_g, carbs_per_100g=excluded.carbs_per_100g,
protein_per_100g=excluded.protein_per_100g, fat_per_100g=excluded.fat_per_100g,
kcal_per_100g=excluded.kcal_per_100g, updated_at=excluded.updated_at, deleted_at=NULL`,
		d.ID, d.Name, d.Category, d.Mode, d.TotalWeightG, d.CarbsPer100g, d.ProteinPer100g, d.FatPer100g, nullableFloat(d.KcalPer100g), now, now)
	return err
}

func (r *DishRepo) Delete(id string) error {
	now := time.Now().Format(time.RFC3339)
	_, err := r.db.Exec(`UPDATE dishes SET deleted_at=?, updated_at=? WHERE id=?`, now, now, id)
	return err
}
