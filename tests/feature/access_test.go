package feature_test

import (
	"errors"
	"fmt"
	"net/url"
	"testing"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/model"

	"app/access"
	"app/database/factories"
	"app/models"
	"app/tests"

	"go.laravel.com/laraveltest"
)

func TestGuestsAreRedirectedFromAccessPages(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{"/dashboard/roles", "/dashboard/permissions", "/dashboard/users"} {
		client.Get(path).AssertRedirect("/login")
	}
}

func TestUsersWithoutAccessAreForbidden(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard/roles").AssertForbidden()
	client.ActingAs(&user).Get("/dashboard/permissions").AssertForbidden()
	client.ActingAs(&user).Get("/dashboard/users").AssertForbidden()
	client.ActingAs(&user).From("/dashboard/roles/create").Post("/dashboard/roles", url.Values{}).AssertForbidden()
}

func TestViewPermissionsAllowListingPages(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	viewer := grantUser(client, access.RolesView, access.PermissionsView, access.UsersView)

	client.ActingAs(&viewer).Get("/dashboard/roles").AssertOK().AssertInertia("Roles/Index")
	client.ActingAs(&viewer).Get("/dashboard/permissions").AssertOK().AssertInertia("Permissions/Index")
	client.ActingAs(&viewer).Get("/dashboard/users").AssertOK().AssertInertia("Users/Index")
}

func TestUsersCanManageRoles(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.RolesCreate, access.RolesUpdate, access.RolesDelete, access.RolesView)

	client.ActingAs(&manager).From("/dashboard/roles/create").Post("/dashboard/roles", url.Values{
		"name":             {"editor"},
		"permission_ids[]": {fmt.Sprint(permissionID(client, access.RolesView))},
	}).AssertRedirect("/dashboard/roles")

	role := findRoleByName(t, client, "editor")
	assertRolePermissions(t, client, role, access.RolesView)

	client.ActingAs(&manager).Put(fmt.Sprintf("/dashboard/roles/%d", role.ID), url.Values{
		"name": {"curator"},
		"permission_ids[]": []string{
			fmt.Sprint(permissionID(client, access.RolesView)),
			fmt.Sprint(permissionID(client, access.PermissionsView)),
		},
	}).AssertRedirect("/dashboard/roles")

	renamed := findRoleByID(t, client, role.ID)
	if renamed.Name != "curator" {
		t.Fatalf("role name %q, want curator", renamed.Name)
	}
	assertRolePermissions(t, client, renamed, access.RolesView, access.PermissionsView)

	client.ActingAs(&manager).Delete(fmt.Sprintf("/dashboard/roles/%d", renamed.ID)).AssertRedirect("/dashboard/roles")

	if _, err := permission.From(client.Context()).FindRole(client.Context(), permission.ID(renamed.ID), access.Guard); !errors.Is(err, permission.ErrNotFound) {
		t.Fatalf("deleted role lookup %v, want ErrNotFound", err)
	}
}

func TestUsersCanManagePermissions(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.PermissionsCreate, access.PermissionsUpdate, access.PermissionsDelete, access.PermissionsView)

	client.ActingAs(&manager).From("/dashboard/permissions/create").Post("/dashboard/permissions", url.Values{
		"name": {"posts.publish"},
	}).AssertRedirect("/dashboard/permissions")

	grant := findPermissionByName(t, client, "posts.publish")

	client.ActingAs(&manager).Put(fmt.Sprintf("/dashboard/permissions/%d", grant.ID), url.Values{
		"name": {"posts.unpublish"},
	}).AssertRedirect("/dashboard/permissions")

	if _, err := permission.From(client.Context()).FindPermission(client.Context(), permission.Name("posts.unpublish"), access.Guard); err != nil {
		t.Fatalf("renamed permission: %v", err)
	}

	client.ActingAs(&manager).Delete(fmt.Sprintf("/dashboard/permissions/%d", grant.ID)).AssertRedirect("/dashboard/permissions")

	if _, err := permission.From(client.Context()).FindPermission(client.Context(), permission.ID(grant.ID), access.Guard); !errors.Is(err, permission.ErrNotFound) {
		t.Fatalf("deleted permission lookup %v, want ErrNotFound", err)
	}
}

func TestReservedRoleNamesAreRejected(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.RolesCreate, access.RolesUpdate)

	client.ActingAs(&manager).From("/dashboard/roles/create").Post("/dashboard/roles", url.Values{
		"name": {"Super-Admin"},
	}).AssertRedirectBackWithErrors("name")

	editor := mustFindOrCreateRole(t, client, "editor")
	client.ActingAs(&manager).From(fmt.Sprintf("/dashboard/roles/%d/edit", editor.ID)).Put(fmt.Sprintf("/dashboard/roles/%d", editor.ID), url.Values{
		"name": {"super-admin"},
	}).AssertRedirectBackWithErrors("name")
}

func TestSuperAdminRoleIsLocked(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.RolesUpdate, access.RolesDelete)

	client.ActingAs(&manager).Put(fmt.Sprintf("/dashboard/roles/%d", roleID(t, client)), url.Values{
		"name": {"hacker"},
	}).AssertForbidden()
	client.ActingAs(&manager).Delete(fmt.Sprintf("/dashboard/roles/%d", roleID(t, client))).AssertForbidden()
}

func TestSuperAdminPassesEveryPermissionCheck(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	user := client.Create(factories.User)
	if err := permission.AssignRole(client.Context(), &user, permission.Name(access.SuperAdminRole)); err != nil {
		t.Fatal(err)
	}

	ok, err := permission.Can(client.Context(), &user, permission.Name("brand.new.permission"))
	if err != nil || !ok {
		t.Fatalf("super-admin Can: %v %v, want true", ok, err)
	}
}

func TestUsersCanManageUserRoles(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.UsersView, access.UsersUpdate)
	target := client.Create(factories.User)
	editor := mustFindOrCreateRole(t, client, "editor")

	client.ActingAs(&manager).Put(fmt.Sprintf("/dashboard/users/%d", target.ID), url.Values{
		"role_ids[]": {fmt.Sprint(editor.ID)},
	}).AssertRedirect("/dashboard/users")

	if has := userHasRole(t, client, &target, editor); !has {
		t.Fatal("target should have the editor role")
	}

	client.ActingAs(&manager).Put(fmt.Sprintf("/dashboard/users/%d", target.ID), url.Values{}).AssertRedirect("/dashboard/users")

	if roles := userRoles(t, client, &target); len(roles) != 0 {
		t.Fatalf("target roles after sync %v, want none", roles)
	}
}

func TestNonSuperAdminCannotGrantSuperAdmin(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.UsersUpdate)
	target := client.Create(factories.User)

	client.ActingAs(&manager).From(fmt.Sprintf("/dashboard/users/%d/edit", target.ID)).Put(fmt.Sprintf("/dashboard/users/%d", target.ID), url.Values{
		"role_ids[]": {fmt.Sprint(roleID(t, client))},
	}).AssertRedirectBackWithErrors("role_ids")
}

func TestUsersCannotEditTheirOwnRoles(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.UsersUpdate)
	editor := mustFindOrCreateRole(t, client, "editor")

	client.ActingAs(&manager).From(fmt.Sprintf("/dashboard/users/%d/edit", manager.ID)).Put(fmt.Sprintf("/dashboard/users/%d", manager.ID), url.Values{
		"role_ids[]": {fmt.Sprint(editor.ID)},
	}).AssertRedirectBackWithErrors("role_ids")
}

func TestAccessSeederIsIdempotent(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")
	client.Seed("access")

	roles, err := model.Query[permission.Role]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(roles) != 1 || roles[0].Name != access.SuperAdminRole {
		t.Fatalf("roles %v, want only super-admin", roles)
	}

	grants, err := model.Query[permission.Permission]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(grants) != len(access.Catalog()) {
		t.Fatalf("permissions %d, want %d", len(grants), len(access.Catalog()))
	}

	assigned, err := permission.From(client.Context()).RolePermissions(client.Context(), permission.FromModel(roles[0]), access.Guard)
	if err != nil {
		t.Fatal(err)
	}
	if len(assigned) != len(access.Catalog()) {
		t.Fatalf("super-admin permissions %d, want %d", len(assigned), len(access.Catalog()))
	}
}

func TestDeletingAPermissionRemovesItFromRoles(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.PermissionsDelete, access.RolesCreate, access.RolesUpdate)
	role := mustFindOrCreateRole(t, client, "publisher")
	grant := findPermissionByName(t, client, access.PermissionsView)

	if err := permission.From(client.Context()).SyncRolePermissions(client.Context(), permission.FromModel(role), access.Guard, permission.FromModel(grant)); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&manager).Delete(fmt.Sprintf("/dashboard/permissions/%d", grant.ID)).AssertRedirect("/dashboard/permissions")

	grants, err := permission.From(client.Context()).RolePermissions(client.Context(), permission.FromModel(role), access.Guard)
	if err != nil {
		t.Fatal(err)
	}
	if len(grants) != 0 {
		t.Fatalf("role permissions %v, want none", grants)
	}
}

func grantUser(client *laraveltest.Client, permissions ...string) models.User {
	user := client.Create(factories.User)
	grants, err := permission.For(client.Context(), &user)
	if err != nil {
		panic(err)
	}
	for _, name := range permissions {
		if err := grants.GivePermissionTo(client.Context(), permission.Name(name)); err != nil {
			panic(err)
		}
	}
	return user
}

func permissionID(client *laraveltest.Client, name string) int64 {
	grant, err := permission.From(client.Context()).FindPermission(client.Context(), permission.Name(name), access.Guard)
	if err != nil {
		panic(err)
	}
	return grant.ID
}

func roleID(t *testing.T, client *laraveltest.Client) int64 {
	t.Helper()
	role, err := permission.From(client.Context()).FindRole(client.Context(), permission.Name(access.SuperAdminRole), access.Guard)
	if err != nil {
		t.Fatal(err)
	}
	return role.ID
}

func mustFindOrCreateRole(t *testing.T, client *laraveltest.Client, name string) permission.Role {
	t.Helper()
	role, err := permission.From(client.Context()).FindOrCreateRole(client.Context(), name, access.Guard)
	if err != nil {
		t.Fatal(err)
	}
	return role
}

func findRoleByName(t *testing.T, client *laraveltest.Client, name string) permission.Role {
	t.Helper()
	role, err := permission.From(client.Context()).FindRole(client.Context(), permission.Name(name), access.Guard)
	if err != nil {
		t.Fatal(err)
	}
	return role
}

func findRoleByID(t *testing.T, client *laraveltest.Client, id int64) permission.Role {
	t.Helper()
	role, err := permission.From(client.Context()).FindRole(client.Context(), permission.ID(id), access.Guard)
	if err != nil {
		t.Fatal(err)
	}
	return role
}

func findPermissionByName(t *testing.T, client *laraveltest.Client, name string) permission.Permission {
	t.Helper()
	grant, err := permission.From(client.Context()).FindPermission(client.Context(), permission.Name(name), access.Guard)
	if err != nil {
		t.Fatal(err)
	}
	return grant
}

func assertRolePermissions(t *testing.T, client *laraveltest.Client, role permission.Role, names ...string) {
	t.Helper()
	grants, err := permission.From(client.Context()).RolePermissions(client.Context(), permission.FromModel(role), access.Guard)
	if err != nil {
		t.Fatal(err)
	}

	if len(grants) != len(names) {
		t.Fatalf("role %q has permissions %v, want %v", role.Name, grants, names)
	}
	for _, name := range names {
		found := false
		for _, grant := range grants {
			if grant.Name == name {
				found = true
			}
		}
		if !found {
			t.Fatalf("role %q has permissions %v, want %q", role.Name, grants, names)
		}
	}
}

func userHasRole(t *testing.T, client *laraveltest.Client, user *models.User, role permission.Role) bool {
	t.Helper()
	grants, err := permission.For(client.Context(), user)
	if err != nil {
		t.Fatal(err)
	}
	has, err := grants.HasRole(client.Context(), permission.FromModel(role))
	if err != nil {
		t.Fatal(err)
	}
	return has
}

func userRoles(t *testing.T, client *laraveltest.Client, user *models.User) []permission.Role {
	t.Helper()
	grants, err := permission.For(client.Context(), user)
	if err != nil {
		t.Fatal(err)
	}
	roles, err := grants.Roles(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return roles
}
