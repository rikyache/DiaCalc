package storage

import (
	"database/sql"
	"errors"
	"time"

	_ "modernc.org/sqlite"
)

func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := migrate(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func migrate(db *sql.DB) error {
	if _, err := db.Exec(`
CREATE TABLE IF NOT EXISTS products (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  brand TEXT NOT NULL DEFAULT '',
  category TEXT NOT NULL DEFAULT '',
  carbs_per_100g REAL NOT NULL CHECK (carbs_per_100g >= 0),
  protein_per_100g REAL NOT NULL CHECK (protein_per_100g >= 0),
  fat_per_100g REAL NOT NULL CHECK (fat_per_100g >= 0),
  kcal_per_100g REAL CHECK (kcal_per_100g IS NULL OR kcal_per_100g >= 0),
  notes TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  deleted_at TEXT
);
CREATE TABLE IF NOT EXISTS dishes (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  category TEXT NOT NULL DEFAULT '',
  mode TEXT NOT NULL DEFAULT 'manual',
  total_weight_g REAL NOT NULL DEFAULT 100,
  carbs_per_100g REAL NOT NULL CHECK (carbs_per_100g >= 0),
  protein_per_100g REAL NOT NULL CHECK (protein_per_100g >= 0),
  fat_per_100g REAL NOT NULL CHECK (fat_per_100g >= 0),
  kcal_per_100g REAL CHECK (kcal_per_100g IS NULL OR kcal_per_100g >= 0),
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  deleted_at TEXT
);
CREATE TABLE IF NOT EXISTS settings (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS meals (
  id TEXT PRIMARY KEY,
  eaten_at TEXT NOT NULL,
  glucose_before_mmol_l REAL,
  target_glucose_mmol_l REAL,
  total_carbs_g REAL NOT NULL,
  total_protein_g REAL NOT NULL,
  total_fat_g REAL NOT NULL,
  total_kcal REAL,
  bread_units REAL,
  insulin_food_units REAL NOT NULL,
  insulin_correction_units REAL NOT NULL,
  insulin_total_units REAL NOT NULL,
  insulin_total_raw_units REAL NOT NULL,
  insulin_actual_units REAL,
  notes TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS meal_items (
  id TEXT PRIMARY KEY,
  meal_id TEXT NOT NULL REFERENCES meals(id) ON DELETE CASCADE,
  source_type TEXT NOT NULL,
  source_id TEXT NOT NULL DEFAULT '',
  name_snapshot TEXT NOT NULL,
  weight_g REAL NOT NULL CHECK (weight_g > 0),
  carbs_per_100g_snapshot REAL NOT NULL,
  protein_per_100g_snapshot REAL NOT NULL,
  fat_per_100g_snapshot REAL NOT NULL,
  kcal_per_100g_snapshot REAL
);
CREATE INDEX IF NOT EXISTS idx_products_search ON products(name, brand, category);
CREATE INDEX IF NOT EXISTS idx_dishes_search ON dishes(name, category);
CREATE INDEX IF NOT EXISTS idx_meals_eaten_at ON meals(eaten_at);
CREATE INDEX IF NOT EXISTS idx_meal_items_meal_id ON meal_items(meal_id);
`); err != nil {
		return err
	}
	if err := addColumnIfMissing(db, "meals", "protein_fat_units", "REAL"); err != nil {
		return err
	}
	return addColumnIfMissing(db, "meals", "insulin_protein_fat_units", "REAL")
}

func addColumnIfMissing(db *sql.DB, table, column, definition string) error {
	rows, err := db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var cid int
		var name, typ string
		var notNull int
		var defaultValue any
		var pk int
		if err := rows.Scan(&cid, &name, &typ, &notNull, &defaultValue, &pk); err != nil {
			return err
		}
		if name == column {
			return rows.Err()
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = db.Exec(`ALTER TABLE ` + table + ` ADD COLUMN ` + column + ` ` + definition)
	return err
}

func parseTime(value string) time.Time {
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Now()
	}
	return t
}

func nullableFloat(value *float64) any {
	if value == nil {
		return nil
	}
	return *value
}

func scanNullableFloat(value sql.NullFloat64) *float64 {
	if !value.Valid {
		return nil
	}
	out := value.Float64
	return &out
}

func ErrNotFound() error {
	return errors.New("not found")
}
