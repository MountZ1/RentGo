package sluggable

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

// GORMExists returns an ExistsFunc that checks whether a value already exists in the given
// model column (including soft-deleted rows to respect database unique constraints).
func GORMExists(db *gorm.DB, model any, column string, excludeID ...any) ExistsFunc {
	return func(ctx context.Context, candidate string) (bool, error) {
		if db == nil {
			return false, fmt.Errorf("sluggable: gorm db must not be nil")
		}
		if !isValidIdentifier(column) {
			return false, fmt.Errorf("sluggable: invalid column name %q", column)
		}

		query := db.WithContext(ctx).Unscoped().Model(model).Where(column+" = ?", candidate)
		if len(excludeID) > 0 && excludeID[0] != nil {
			query = query.Where("id <> ?", excludeID[0])
		}

		var count int64
		if err := query.Limit(1).Count(&count).Error; err != nil {
			return false, err
		}
		return count > 0, nil
	}
}

// UniqueGORM generates a unique slug for source by checking the specified GORM model column.
func UniqueGORM(ctx context.Context, db *gorm.DB, model any, column string, source string, opts ...Option) (string, error) {
	return Unique(ctx, source, GORMExists(db, model, column), opts...)
}

// UniqueGORMExcluding generates a unique slug for source while excluding the record with excludeID.
func UniqueGORMExcluding(ctx context.Context, db *gorm.DB, model any, column string, source string, excludeID any, opts ...Option) (string, error) {
	return Unique(ctx, source, GORMExists(db, model, column, excludeID), opts...)
}

func isValidIdentifier(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range strings.TrimSpace(name) {
		isAlphaNum := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_'
		if !isAlphaNum {
			return false
		}
	}
	return len(strings.TrimSpace(name)) == len(name)
}
