package seeders

import (
	"context"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/model"

	"app/access"
)

func seedAccess(ctx context.Context) error {
	registrar := permission.From(ctx)

	for _, name := range access.Catalog() {
		if _, err := registrar.FindOrCreatePermission(ctx, name, access.Guard); err != nil {
			return err
		}
	}

	role, err := registrar.FindOrCreateRole(ctx, access.SuperAdminRole, access.Guard)
	if err != nil {
		return err
	}

	grants, err := model.Query[permission.Permission]().
		Where("guard_name", "=", access.Guard).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}

	refs := make([]permission.Ref, 0, len(grants))
	for _, grant := range grants {
		refs = append(refs, permission.FromModel(grant))
	}

	return registrar.SyncRolePermissions(ctx, permission.FromModel(role), access.Guard, refs...)
}
