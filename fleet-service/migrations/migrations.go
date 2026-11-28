package migrations

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"gorm.io/gorm"
)

const (
	mysqlTableOptions = "ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci"
	lockTimeoutSec    = 30
)

// Migration defines a single versioned, reversible GORM migration.
type Migration struct {
	ID       string
	Migrate  func(tx *gorm.DB) error
	Rollback func(tx *gorm.DB) error
}

// MigrationStatus reports whether a registered migration has been applied.
type MigrationStatus struct {
	ID        string
	Applied   bool
	AppliedAt *time.Time
}

type schemaMigration struct {
	Version   string    `gorm:"column:version;type:varchar(255);primaryKey"`
	AppliedAt time.Time `gorm:"column:applied_at;type:datetime(3);not null"`
}

func (schemaMigration) TableName() string {
	return "schema_migrations"
}

var registry []Migration

func register(m Migration) {
	registry = append(registry, m)
}

// All returns a validated, ascending-sorted copy of all registered migrations.
func All() ([]Migration, error) {
	return normalizeMigrations(registry)
}

func normalizeMigrations(list []Migration) ([]Migration, error) {
	seen := make(map[string]struct{}, len(list))
	out := make([]Migration, 0, len(list))

	for _, m := range list {
		if m.ID == "" {
			return nil, errors.New("migrations: migration ID must not be empty")
		}
		if m.Migrate == nil {
			return nil, fmt.Errorf("migrations: migration %s has nil Migrate function", m.ID)
		}
		if _, exists := seen[m.ID]; exists {
			return nil, fmt.Errorf("migrations: duplicate migration ID %q", m.ID)
		}
		seen[m.ID] = struct{}{}
		out = append(out, m)
	}

	sort.Slice(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})

	return out, nil
}

// Up applies all pending migrations in ascending order under an advisory database lock.
func Up(ctx context.Context, db *gorm.DB) error {
	return UpWithMigrations(ctx, db, registry)
}

// UpWithMigrations applies the provided migrations in ascending order under an advisory lock.
func UpWithMigrations(ctx context.Context, db *gorm.DB, list []Migration) error {
	if db == nil {
		return errors.New("migrations: db must not be nil")
	}

	migrations, err := normalizeMigrations(list)
	if err != nil {
		return err
	}

	return db.WithContext(ctx).Connection(func(conn *gorm.DB) error {
		session := func() *gorm.DB {
			return conn.Session(&gorm.Session{NewDB: true})
		}

		release, err := acquireAdvisoryLock(ctx, session)
		if err != nil {
			return err
		}
		defer release()

		if err := ensureTrackingTable(session()); err != nil {
			return err
		}

		applied, err := appliedMap(session())
		if err != nil {
			return err
		}

		for _, m := range migrations {
			if _, ok := applied[m.ID]; ok {
				continue
			}

			if err := m.Migrate(session()); err != nil {
				return fmt.Errorf("apply migration %s: %w", m.ID, err)
			}

			record := schemaMigration{
				Version:   m.ID,
				AppliedAt: time.Now().UTC(),
			}
			if err := session().Create(&record).Error; err != nil {
				return fmt.Errorf("record migration %s: %w", m.ID, err)
			}
		}

		return nil
	})
}

// Down rolls back up to steps applied migrations in descending order under an advisory lock.
// If steps <= 0, it rolls back 1 migration.
func Down(ctx context.Context, db *gorm.DB, steps int) error {
	return DownWithMigrations(ctx, db, registry, steps)
}

// DownWithMigrations rolls back up to steps migrations from the provided list.
func DownWithMigrations(ctx context.Context, db *gorm.DB, list []Migration, steps int) error {
	if db == nil {
		return errors.New("migrations: db must not be nil")
	}
	if steps <= 0 {
		steps = 1
	}

	migrations, err := normalizeMigrations(list)
	if err != nil {
		return err
	}

	return db.WithContext(ctx).Connection(func(conn *gorm.DB) error {
		session := func() *gorm.DB {
			return conn.Session(&gorm.Session{NewDB: true})
		}

		release, err := acquireAdvisoryLock(ctx, session)
		if err != nil {
			return err
		}
		defer release()

		if err := ensureTrackingTable(session()); err != nil {
			return err
		}

		applied, err := appliedMap(session())
		if err != nil {
			return err
		}

		rolledBack := 0
		for i := len(migrations) - 1; i >= 0 && rolledBack < steps; i-- {
			m := migrations[i]
			if _, ok := applied[m.ID]; !ok {
				continue
			}
			if m.Rollback == nil {
				return fmt.Errorf("migration %s has no Rollback function", m.ID)
			}

			if err := m.Rollback(session()); err != nil {
				return fmt.Errorf("rollback migration %s: %w", m.ID, err)
			}

			if err := session().Where("version = ?", m.ID).Delete(&schemaMigration{}).Error; err != nil {
				return fmt.Errorf("delete migration record %s: %w", m.ID, err)
			}
			rolledBack++
		}

		return nil
	})
}

// Status returns the status of all registered migrations.
func Status(ctx context.Context, db *gorm.DB) ([]MigrationStatus, error) {
	if db == nil {
		return nil, errors.New("migrations: db must not be nil")
	}

	migrations, err := All()
	if err != nil {
		return nil, err
	}

	conn := db.WithContext(ctx)
	if !conn.Migrator().HasTable(&schemaMigration{}) {
		statuses := make([]MigrationStatus, 0, len(migrations))
		for _, m := range migrations {
			statuses = append(statuses, MigrationStatus{ID: m.ID})
		}
		return statuses, nil
	}

	applied, err := appliedMap(conn)
	if err != nil {
		return nil, err
	}

	statuses := make([]MigrationStatus, 0, len(migrations))
	for _, m := range migrations {
		entry := MigrationStatus{ID: m.ID}
		if rec, ok := applied[m.ID]; ok {
			t := rec.AppliedAt
			entry.Applied = true
			entry.AppliedAt = &t
		}
		statuses = append(statuses, entry)
	}

	return statuses, nil
}

func ensureTrackingTable(db *gorm.DB) error {
	if db.Migrator().HasTable(&schemaMigration{}) {
		return nil
	}

	if err := withMySQLTableOptions(db).Migrator().CreateTable(&schemaMigration{}); err != nil {
		return fmt.Errorf("create schema_migrations table: %w", err)
	}
	return nil
}

func appliedMap(db *gorm.DB) (map[string]schemaMigration, error) {
	var records []schemaMigration
	if err := db.Find(&records).Error; err != nil {
		return nil, fmt.Errorf("query schema_migrations: %w", err)
	}

	out := make(map[string]schemaMigration, len(records))
	for _, rec := range records {
		out[rec.Version] = rec
	}
	return out, nil
}

func acquireAdvisoryLock(ctx context.Context, session func() *gorm.DB) (func(), error) {
	probe := session()
	if probe.Dialector.Name() != "mysql" {
		return func() {}, nil
	}

	var dbName string
	if err := session().WithContext(ctx).Raw("SELECT DATABASE()").Scan(&dbName).Error; err != nil {
		return nil, fmt.Errorf("resolve current database for lock: %w", err)
	}
	lockName := "fleet_service_migrations:" + dbName

	var acquired *int
	if err := session().WithContext(ctx).Raw("SELECT GET_LOCK(?, ?)", lockName, lockTimeoutSec).Scan(&acquired).Error; err != nil {
		return nil, fmt.Errorf("acquire migration lock %q: %w", lockName, err)
	}
	if acquired == nil || *acquired != 1 {
		return nil, fmt.Errorf("timed out acquiring migration lock %q", lockName)
	}

	return func() {
		releaseCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = session().WithContext(releaseCtx).Exec("SELECT RELEASE_LOCK(?)", lockName).Error
	}, nil
}

func withMySQLTableOptions(db *gorm.DB) *gorm.DB {
	if db.Dialector.Name() == "mysql" {
		return db.Set("gorm:table_options", mysqlTableOptions)
	}
	return db
}
