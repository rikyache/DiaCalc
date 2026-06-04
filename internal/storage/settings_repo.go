package storage

import (
	"database/sql"
	"encoding/json"
	"time"

	"diabet/internal/domain"
)

type SettingsRepo struct {
	db *sql.DB
}

func NewSettingsRepo(db *sql.DB) *SettingsRepo {
	return &SettingsRepo{db: db}
}

func DefaultSettings() domain.Settings {
	return domain.Settings{
		CarbRatioGPerUnit:             10,
		InsulinSensitivityMmolPerUnit: 2,
		TargetGlucoseMmolL:            6,
		DoseRoundingStep:              0.5,
		CarbsPerBreadUnit:             10,
		EnableBreadUnits:              true,
	}
}

func (r *SettingsRepo) Get() (domain.Settings, error) {
	var raw string
	err := r.db.QueryRow(`SELECT value FROM settings WHERE key='user'`).Scan(&raw)
	if err == sql.ErrNoRows {
		return DefaultSettings(), nil
	}
	if err != nil {
		return domain.Settings{}, err
	}
	var settings domain.Settings
	if err := json.Unmarshal([]byte(raw), &settings); err != nil {
		return domain.Settings{}, err
	}
	return settings, nil
}

func (r *SettingsRepo) Save(settings domain.Settings) error {
	raw, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(`INSERT INTO settings (key,value,updated_at) VALUES ('user',?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value, updated_at=excluded.updated_at`, string(raw), time.Now().Format(time.RFC3339))
	return err
}
