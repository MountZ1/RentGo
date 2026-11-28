package migrations

import (
	"time"

	"gorm.io/gorm"
)

// garageV1 is an immutable schema snapshot for migration 000001_create_garages_table.
// Keeping migration schemas independent from internal/model prevents future model edits
// from unintentionally altering historical migrations.
type garageV1 struct {
	ID         uint64         `gorm:"column:id;primaryKey;autoIncrement"`
	Name       string         `gorm:"column:name;type:varchar(255);not null"`
	Code       string         `gorm:"column:code;type:varchar(255);not null;uniqueIndex:uk_garages_code"`
	Province   string         `gorm:"column:province;type:varchar(100);not null;index:idx_garages_province_city,priority:1"`
	City       string         `gorm:"column:city;type:varchar(100);not null;index:idx_garages_province_city,priority:2"`
	Address    string         `gorm:"column:address;type:text;not null"`
	PostalCode string         `gorm:"column:postal_code;type:varchar(20);not null"`
	CreatedAt  time.Time      `gorm:"column:created_at;type:datetime(3);not null;autoCreateTime"`
	UpdatedAt  time.Time      `gorm:"column:updated_at;type:datetime(3);not null;autoUpdateTime"`
	DeletedAt  gorm.DeletedAt `gorm:"column:deleted_at;type:datetime(3);index:idx_garages_deleted_at"`
}

func (garageV1) TableName() string {
	return "garages"
}

func init() {
	register(Migration{
		ID: "000001_create_garages_table",
		Migrate: func(tx *gorm.DB) error {
			if tx.Migrator().HasTable(&garageV1{}) {
				return nil
			}
			return withMySQLTableOptions(tx).Migrator().CreateTable(&garageV1{})
		},
		Rollback: func(tx *gorm.DB) error {
			if !tx.Migrator().HasTable(&garageV1{}) {
				return nil
			}
			return tx.Migrator().DropTable(&garageV1{})
		},
	})
}
