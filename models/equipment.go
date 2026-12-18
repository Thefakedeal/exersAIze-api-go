package models

import "time"

type Equipment struct {
	ID          int64             `json:"id"`
	Name        string            `json:"name"`
	Category    EquipmentCategory `json:"category" db:",default"`
	Description *string           `json:"description"`
	Exercises   []Exercise        `json:"exercises,omitzero" model:"belongs_to_many"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

type EquipmentCategory string

const (
	EquipmentCategoryFreeWeights EquipmentCategory = "free_weights"
	EquipmentCategoryMachines    EquipmentCategory = "machines"
	EquipmentCategoryAccessories EquipmentCategory = "accessories"
)

func EquipmentCategories() []EquipmentCategory {
	return []EquipmentCategory{
		EquipmentCategoryFreeWeights,
		EquipmentCategoryMachines,
		EquipmentCategoryAccessories,
	}
}
