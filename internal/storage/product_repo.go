package storage

import (
	"database/sql"
	"strings"
	"time"

	"diacalc/internal/domain"
)

type ProductRepo struct {
	db *sql.DB
}

func NewProductRepo(db *sql.DB) *ProductRepo {
	return &ProductRepo{db: db}
}

func (r *ProductRepo) List(query string) ([]domain.Product, error) {
	var rows *sql.Rows
	var err error
	if strings.TrimSpace(query) == "" {
		rows, err = r.db.Query(`SELECT id,name,brand,category,carbs_per_100g,protein_per_100g,fat_per_100g,kcal_per_100g,notes,created_at,updated_at FROM products WHERE deleted_at IS NULL ORDER BY name`)
	} else {
		like := "%" + strings.ToLower(strings.TrimSpace(query)) + "%"
		rows, err = r.db.Query(`SELECT id,name,brand,category,carbs_per_100g,protein_per_100g,fat_per_100g,kcal_per_100g,notes,created_at,updated_at FROM products WHERE deleted_at IS NULL AND (lower(name) LIKE ? OR lower(brand) LIKE ? OR lower(category) LIKE ?) ORDER BY name`, like, like, like)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []domain.Product
	for rows.Next() {
		var p domain.Product
		var kcal sql.NullFloat64
		var created, updated string
		if err := rows.Scan(&p.ID, &p.Name, &p.Brand, &p.Category, &p.CarbsPer100g, &p.ProteinPer100g, &p.FatPer100g, &kcal, &p.Notes, &created, &updated); err != nil {
			return nil, err
		}
		p.KcalPer100g = scanNullableFloat(kcal)
		p.CreatedAt = parseTime(created)
		p.UpdatedAt = parseTime(updated)
		products = append(products, p)
	}
	return products, rows.Err()
}

func (r *ProductRepo) Save(p domain.Product) error {
	now := time.Now().Format(time.RFC3339)
	_, err := r.db.Exec(`
INSERT INTO products (id,name,brand,category,carbs_per_100g,protein_per_100g,fat_per_100g,kcal_per_100g,notes,created_at,updated_at)
VALUES (?,?,?,?,?,?,?,?,?,?,?)
ON CONFLICT(id) DO UPDATE SET
name=excluded.name, brand=excluded.brand, category=excluded.category,
carbs_per_100g=excluded.carbs_per_100g, protein_per_100g=excluded.protein_per_100g,
fat_per_100g=excluded.fat_per_100g, kcal_per_100g=excluded.kcal_per_100g,
notes=excluded.notes, updated_at=excluded.updated_at, deleted_at=NULL`,
		p.ID, p.Name, p.Brand, p.Category, p.CarbsPer100g, p.ProteinPer100g, p.FatPer100g, nullableFloat(p.KcalPer100g), p.Notes, now, now)
	return err
}

func (r *ProductRepo) Delete(id string) error {
	_, err := r.db.Exec(`UPDATE products SET deleted_at=?, updated_at=? WHERE id=?`, time.Now().Format(time.RFC3339), time.Now().Format(time.RFC3339), id)
	return err
}
