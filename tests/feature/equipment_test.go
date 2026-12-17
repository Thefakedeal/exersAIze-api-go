package feature_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/model"

	"app/access"
	"app/database/factories"
	"app/models"
	"app/tests"

	"go.laravel.com/laraveltest"
)

type equipmentIndexResponse struct {
	Data []models.Equipment `json:"data"`
}

type equipmentCatalogEntry struct {
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
}

func TestGuestsAreRedirectedFromEquipmentPages(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{"/dashboard/equipment", "/dashboard/equipment/create"} {
		client.Get(path).AssertRedirect("/login")
	}
}

func TestUsersWithoutEquipmentPermissionAreForbidden(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard/equipment").AssertForbidden()
	client.ActingAs(&user).From("/dashboard/equipment/create").Post("/dashboard/equipment", url.Values{"name": {"Treadmill"}}).AssertForbidden()
	client.ActingAs(&user).Put("/dashboard/equipment/1", url.Values{"name": {"Treadmill"}}).AssertForbidden()
	client.ActingAs(&user).Delete("/dashboard/equipment/1").AssertForbidden()
}

func TestEquipmentViewPermissionAllowsListOnly(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	viewer := grantUser(client, access.EquipmentView)

	client.ActingAs(&viewer).Get("/dashboard/equipment").AssertOK().AssertInertia("Equipment/Index")
	client.ActingAs(&viewer).Get("/dashboard/equipment/create").AssertForbidden()
	client.ActingAs(&viewer).From("/dashboard/equipment/create").Post("/dashboard/equipment", url.Values{"name": {"Treadmill"}}).AssertForbidden()
	client.ActingAs(&viewer).Put("/dashboard/equipment/1", url.Values{"name": {"Rowing Machine"}}).AssertForbidden()
	client.ActingAs(&viewer).Delete("/dashboard/equipment/1").AssertForbidden()
}

func TestUsersCanStoreEquipment(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.EquipmentView, access.EquipmentCreate)

	client.ActingAs(&manager).From("/dashboard/equipment/create").Post("/dashboard/equipment", url.Values{
		"name":     {"Treadmill"},
		"category": {"machines"},
	}).AssertRedirect("/dashboard/equipment")

	equipment := findEquipmentByName(t, client, "Treadmill")
	if equipment.Category != models.EquipmentCategoryMachines {
		t.Fatalf("category %q, want machines", equipment.Category)
	}
	if equipment.Description != nil {
		t.Fatalf("description %v, want nil", *equipment.Description)
	}

	client.ActingAs(&manager).From("/dashboard/equipment/create").Post("/dashboard/equipment", url.Values{
		"name":     {"Treadmill"},
		"category": {"machines"},
	}).AssertRedirectBackWithErrors("name")

	client.ActingAs(&manager).From("/dashboard/equipment/create").Post("/dashboard/equipment", url.Values{
		"name":     {"Kettlebells"},
		"category": {"furniture"},
	}).AssertRedirectBackWithErrors("category")

	client.AssertDatabaseCount("equipment", 1)
}

func TestUsersCanUpdateEquipment(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.EquipmentCreate, access.EquipmentUpdate)

	for _, name := range []string{"Treadmill", "Rowing Machine"} {
		client.ActingAs(&manager).From("/dashboard/equipment/create").Post("/dashboard/equipment", url.Values{
			"name":     {name},
			"category": {"machines"},
		}).AssertRedirect("/dashboard/equipment")
	}

	treadmill := findEquipmentByName(t, client, "Treadmill")

	client.ActingAs(&manager).From(equipmentEditPath(treadmill.ID)).Put(equipmentPath(treadmill.ID), url.Values{
		"name":     {"Stair Climber"},
		"category": {"free_weights"},
	}).AssertRedirect("/dashboard/equipment")

	renamed := findEquipmentByID(t, client, treadmill.ID)
	if renamed.Name != "Stair Climber" {
		t.Fatalf("equipment name %q, want Stair Climber", renamed.Name)
	}
	if renamed.Category != models.EquipmentCategoryFreeWeights {
		t.Fatalf("category %q, want free_weights", renamed.Category)
	}

	client.ActingAs(&manager).From(equipmentEditPath(treadmill.ID)).Put(equipmentPath(treadmill.ID), url.Values{
		"name":     {"Stair Climber"},
		"category": {"furniture"},
	}).AssertRedirectBackWithErrors("category")

	client.ActingAs(&manager).From(equipmentEditPath(treadmill.ID)).Put(equipmentPath(treadmill.ID), url.Values{
		"name":     {"Rowing Machine"},
		"category": {"machines"},
	}).AssertRedirectBackWithErrors("name")

	client.ActingAs(&manager).Put(equipmentPath(999999), url.Values{"name": {"Ghost"}}).AssertNotFound()
}

func TestUsersCanDestroyEquipment(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	manager := grantUser(client, access.EquipmentCreate, access.EquipmentDelete)

	client.ActingAs(&manager).From("/dashboard/equipment/create").Post("/dashboard/equipment", url.Values{
		"name":     {"Treadmill"},
		"category": {"machines"},
	}).AssertRedirect("/dashboard/equipment")

	equipment := findEquipmentByName(t, client, "Treadmill")

	client.ActingAs(&manager).Delete(equipmentPath(equipment.ID)).AssertRedirect("/dashboard/equipment")
	client.AssertModelMissing(&equipment)

	client.ActingAs(&manager).Delete(equipmentPath(equipment.ID)).AssertNotFound()
}

func TestEquipmentAPIIsPublicAndOrdered(t *testing.T) {
	client := tests.New(t)
	client.Seed("equipment")

	body := client.GetJSON("/api/equipment").AssertOK().JSON[equipmentIndexResponse]()

	want := len(equipmentCatalog(t))
	if len(body.Data) != want {
		t.Fatalf("equipment %d, want %d", len(body.Data), want)
	}

	// Compare against the database's own name ordering so the assertion holds
	// for every supported collation, not just byte order.
	ordered, err := model.Query[models.Equipment]().OrderBy("name").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for i := range body.Data {
		if body.Data[i].Name != ordered[i].Name {
			t.Fatalf("equipment %d is %q, want %q", i, body.Data[i].Name, ordered[i].Name)
		}
	}
}

func TestEquipmentSeederImportsTheJSONCatalog(t *testing.T) {
	client := tests.New(t)
	client.Seed("equipment")
	client.Seed("equipment")

	catalog := equipmentCatalog(t)
	client.AssertDatabaseCount("equipment", len(catalog))

	for _, entry := range catalog {
		equipment, err := model.Query[models.Equipment]().Where("name", "=", entry.Name).First(client.Context())
		if err != nil {
			t.Fatalf("%s: %v", entry.Name, err)
		}
		if string(equipment.Category) != entry.Category {
			t.Fatalf("%s category %q, want %q", entry.Name, equipment.Category, entry.Category)
		}

		description := ""
		if equipment.Description != nil {
			description = *equipment.Description
		}
		if description != entry.Description {
			t.Fatalf("%s description %q, want %q", entry.Name, description, entry.Description)
		}
	}
}

func TestDashboardGatesEquipmentNavByPermission(t *testing.T) {
	client := tests.New(t)
	client.Seed("access")

	plain := client.Create(factories.User)
	client.ActingAs(&plain).Get("/dashboard").AssertSee(`"equipment.view":false`).AssertDontSee(`"equipment.view":true`)

	viewer := grantUser(client, access.EquipmentView)
	client.ActingAs(&viewer).Get("/dashboard").AssertSee(`"equipment.view":true`)
}

func equipmentPath(id int64) string {
	return fmt.Sprintf("/dashboard/equipment/%d", id)
}

func equipmentEditPath(id int64) string {
	return fmt.Sprintf("/dashboard/equipment/%d/edit", id)
}

func findEquipmentByName(t *testing.T, client *laraveltest.Client, name string) models.Equipment {
	t.Helper()
	equipment, err := model.Query[models.Equipment]().Where("name", "=", name).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return equipment
}

func findEquipmentByID(t *testing.T, client *laraveltest.Client, id int64) models.Equipment {
	t.Helper()
	equipment, err := model.Query[models.Equipment]().Where("id", "=", id).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return equipment
}

func equipmentCatalog(t *testing.T) []equipmentCatalogEntry {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join(config.Root(), "database", "seeders", "equipment.json"))
	if err != nil {
		t.Fatal(err)
	}

	var catalog []equipmentCatalogEntry
	if err := json.Unmarshal(raw, &catalog); err != nil {
		t.Fatal(err)
	}

	return catalog
}
