package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// renameMachinesPermissions runs before the permission package creates its
// tables on a fresh database, where there is nothing to rename yet.
func renameMachinesPermissions(ctx context.Context) error {
	exists, err := schema.HasTable(ctx, "permissions")
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}

	for _, ability := range []string{"view", "create", "update", "delete"} {
		legacy, current := "machines."+ability, "equipment."+ability

		taken, err := db.Table("permissions").Where("name", "=", current).Exists(ctx)
		if err != nil {
			return err
		}
		if taken {
			if _, err := db.Table("permissions").Where("name", "=", legacy).Delete(ctx); err != nil {
				return err
			}
			continue
		}

		if _, err := db.Table("permissions").Where("name", "=", legacy).Update(ctx, db.Values{"name": current}); err != nil {
			return err
		}
	}

	return nil
}
