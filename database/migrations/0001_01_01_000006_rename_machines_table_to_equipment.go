package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func renameMachinesTableToEquipment(ctx context.Context) error {
	return schema.Rename(ctx, "machines", "equipment")
}
