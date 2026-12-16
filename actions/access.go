package actions

import (
	"context"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/access"
	"app/models"
)

func CreateRole(ctx context.Context, name string, permissionIDs []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		role, err := permission.From(ctx).CreateRole(ctx, name, access.Guard)
		if err != nil {
			return err
		}

		return SyncRolePermissions(ctx, permission.FromModel(role), permissionIDs)
	})
}

func UpdateRole(ctx context.Context, role *permission.Role, name string, permissionIDs []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if role.Name != name {
			role.Name = name
			if err := model.Save(ctx, role); err != nil {
				return err
			}
		}

		return SyncRolePermissions(ctx, permission.FromModel(*role), permissionIDs)
	})
}

func DeleteRole(ctx context.Context, role *permission.Role) error {
	return permission.From(ctx).DeleteRole(ctx, permission.FromModel(*role), access.Guard)
}

func CreatePermission(ctx context.Context, name string) (permission.Permission, error) {
	return permission.From(ctx).CreatePermission(ctx, name, access.Guard)
}

func UpdatePermission(ctx context.Context, grant *permission.Permission, name string) error {
	grant.Name = name
	return model.Save(ctx, grant)
}

func DeletePermission(ctx context.Context, grant *permission.Permission) error {
	return permission.From(ctx).DeletePermission(ctx, permission.FromModel(*grant), access.Guard)
}

func SyncRolePermissions(ctx context.Context, role permission.Ref, permissionIDs []int64) error {
	refs := make([]permission.Ref, 0, len(permissionIDs))
	for _, id := range dedupe(permissionIDs) {
		refs = append(refs, permission.ID(id))
	}

	return permission.From(ctx).SyncRolePermissions(ctx, role, access.Guard, refs...)
}

func SyncUserRoles(ctx context.Context, user *models.User, roleIDs []int64) error {
	grants, err := permission.For(ctx, user)
	if err != nil {
		return err
	}

	refs := make([]permission.Ref, 0, len(roleIDs))
	for _, id := range dedupe(roleIDs) {
		refs = append(refs, permission.ID(id))
	}

	return grants.SyncRoles(ctx, refs...)
}

func dedupe(ids []int64) []int64 {
	seen := map[int64]bool{}
	unique := []int64{}
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}
	return unique
}
