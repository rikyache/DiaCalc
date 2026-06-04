package storage

import (
	"database/sql"
	"encoding/json"
	"time"

	"diacalc/internal/domain"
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
		EnableProteinFatUnits:         true,
		ProteinFatUnitsPerInsulinUnit: 1,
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
	var existing map[string]any
	if err := json.Unmarshal([]byte(raw), &existing); err == nil {
		if _, ok := existing["enableProteinFatUnits"]; !ok {
			settings.EnableProteinFatUnits = true
		}
	}
	return normalizeSettings(settings), nil
}

func (r *SettingsRepo) Save(settings domain.Settings) error {
	raw, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(`INSERT INTO settings (key,value,updated_at) VALUES ('user',?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value, updated_at=excluded.updated_at`, string(raw), time.Now().Format(time.RFC3339))
	return err
}

func normalizeSettings(settings domain.Settings) domain.Settings {
	defaults := DefaultSettings()
	if settings.CarbRatioGPerUnit <= 0 {
		settings.CarbRatioGPerUnit = defaults.CarbRatioGPerUnit
	}
	if settings.InsulinSensitivityMmolPerUnit <= 0 {
		settings.InsulinSensitivityMmolPerUnit = defaults.InsulinSensitivityMmolPerUnit
	}
	if settings.TargetGlucoseMmolL <= 0 {
		settings.TargetGlucoseMmolL = defaults.TargetGlucoseMmolL
	}
	if settings.DoseRoundingStep <= 0 {
		settings.DoseRoundingStep = defaults.DoseRoundingStep
	}
	if settings.CarbsPerBreadUnit <= 0 {
		settings.CarbsPerBreadUnit = defaults.CarbsPerBreadUnit
	}
	if settings.ProteinFatUnitsPerInsulinUnit <= 0 {
		settings.ProteinFatUnitsPerInsulinUnit = defaults.ProteinFatUnitsPerInsulinUnit
	}
	return settings
}
