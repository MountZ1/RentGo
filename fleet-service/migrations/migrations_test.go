package migrations

import (
	"context"
	"testing"

	"gorm.io/gorm"
)

func TestAllIncludesGaragesMigration(t *testing.T) {
	all, err := All()
	if err != nil {
		t.Fatalf("All() error = %v", err)
	}
	if len(all) == 0 {
		t.Fatal("All() returned no migrations")
	}
	if all[0].ID != "000001_create_garages_table" {
		t.Errorf("first migration ID = %q, want %q", all[0].ID, "000001_create_garages_table")
	}
	if all[0].Migrate == nil || all[0].Rollback == nil {
		t.Error("expected both Migrate and Rollback to be defined")
	}
}

func TestNormalizeMigrationsValidationAndSorting(t *testing.T) {
	noop := func(*gorm.DB) error { return nil }

	sorted, err := normalizeMigrations([]Migration{
		{ID: "000002_second", Migrate: noop},
		{ID: "000001_first", Migrate: noop},
	})
	if err != nil {
		t.Fatalf("normalizeMigrations() error = %v", err)
	}
	if sorted[0].ID != "000001_first" || sorted[1].ID != "000002_second" {
		t.Errorf("unexpected sort order: %+v", sorted)
	}

	if _, err := normalizeMigrations([]Migration{
		{ID: "000001_dup", Migrate: noop},
		{ID: "000001_dup", Migrate: noop},
	}); err == nil {
		t.Error("expected duplicate ID error")
	}

	if _, err := normalizeMigrations([]Migration{
		{ID: "", Migrate: noop},
	}); err == nil {
		t.Error("expected empty ID error")
	}

	if _, err := normalizeMigrations([]Migration{
		{ID: "000001_nil_fn", Migrate: nil},
	}); err == nil {
		t.Error("expected nil Migrate error")
	}
}

func TestNilDBRejected(t *testing.T) {
	ctx := context.Background()
	if err := Up(ctx, nil); err == nil {
		t.Error("Up(nil) expected error")
	}
	if err := Down(ctx, nil, 1); err == nil {
		t.Error("Down(nil) expected error")
	}
	if _, err := Status(ctx, nil); err == nil {
		t.Error("Status(nil) expected error")
	}
}
