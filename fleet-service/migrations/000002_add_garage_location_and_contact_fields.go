package migrations

import (
	"fmt"

	"gorm.io/gorm"
)

type garageV2 struct {
	Latitude  *float64 `gorm:"column:latitude;type:decimal(10,7)"`
	Longitude *float64 `gorm:"column:longitude;type:decimal(10,7)"`
	Status    string   `gorm:"column:status;type:varchar(20);not null;default:active"`
	Phone     string   `gorm:"column:phone;type:varchar(30);not null;default:''"`
	Email     *string  `gorm:"column:email;type:varchar(255)"`
}

func (garageV2) TableName() string {
	return "garages"
}

func init() {
	register(Migration{
		ID: "000002_add_garage_location_and_contact_fields",
		Migrate: func(tx *gorm.DB) error {
			if !tx.Migrator().HasTable(&garageV2{}) {
				return fmt.Errorf("garages table does not exist")
			}
			for _, column := range []string{"Latitude", "Longitude", "Status", "Phone", "Email"} {
				if !tx.Migrator().HasColumn(&garageV2{}, column) {
					if err := tx.Migrator().AddColumn(&garageV2{}, column); err != nil {
						return err
					}
				}
			}
			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			if !tx.Migrator().HasTable(&garageV2{}) {
				return nil
			}
			for _, column := range []string{"Email", "Phone", "Status", "Longitude", "Latitude"} {
				if tx.Migrator().HasColumn(&garageV2{}, column) {
					if err := tx.Migrator().DropColumn(&garageV2{}, column); err != nil {
						return err
					}
				}
			}
			return nil
		},
	})
}
