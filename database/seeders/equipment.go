package seeders

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

//go:embed equipment.json
var equipmentJSON []byte

func seedEquipment(ctx context.Context) error {
	var catalog []struct {
		Name        string                   `json:"name"`
		Category    models.EquipmentCategory `json:"category"`
		Description *string                  `json:"description"`
	}
	if err := json.Unmarshal(equipmentJSON, &catalog); err != nil {
		return fmt.Errorf("parse equipment.json: %w", err)
	}

	for _, entry := range catalog {
		if !slices.Contains(models.EquipmentCategories(), entry.Category) {
			return fmt.Errorf("equipment.json: %q has unknown category %q", entry.Name, entry.Category)
		}

		values := db.Values{"category": entry.Category, "description": entry.Description}
		if _, _, err := model.FirstOrCreate[models.Equipment](ctx, db.Values{"name": entry.Name}, values); err != nil {
			return err
		}
	}

	return nil
}
