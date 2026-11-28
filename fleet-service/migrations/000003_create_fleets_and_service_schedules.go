package migrations

import (
	"time"

	"gorm.io/gorm"
)

type fleetV1 struct {
	ID            uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	PlateNumber   string    `gorm:"column:plate_number;type:varchar(20);not null;uniqueIndex:uk_fleets_plate_number"`
	Brand         string    `gorm:"column:brand;type:varchar(100);not null"`
	Model         string    `gorm:"column:model;type:varchar(100);not null"`
	Year          uint16    `gorm:"column:year;not null"`
	Type          string    `gorm:"column:type;type:varchar(20);not null"`
	SeatCapacity  uint8     `gorm:"column:seat_capacity;not null"`
	GarageID      uint64    `gorm:"column:garage_id;not null;index:idx_fleets_garage_id"`
	Status        string    `gorm:"column:status;type:varchar(20);not null;default:active"`
	OdometerKM    uint64    `gorm:"column:odometer_km;not null;default:0"`
	NextServiceKM uint64    `gorm:"column:next_service_km;not null;default:0"`
	Photos        []string  `gorm:"column:photos;type:json;serializer:json;not null"`
	Description   string    `gorm:"column:description;type:text;not null"`
	CreatedAt     time.Time `gorm:"column:created_at;type:datetime(3);not null;autoCreateTime"`
	UpdatedAt     time.Time `gorm:"column:updated_at;type:datetime(3);not null;autoUpdateTime"`
	Garage        garageV1  `gorm:"foreignKey:GarageID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
}

func (fleetV1) TableName() string {
	return "fleets"
}

type serviceScheduleV1 struct {
	ID             uint64     `gorm:"column:id;primaryKey;autoIncrement"`
	FleetID        uint64     `gorm:"column:fleet_id;not null;index:idx_service_schedules_fleet_id"`
	Type           string     `gorm:"column:type;type:varchar(20);not null"`
	Status         string     `gorm:"column:status;type:varchar(20);not null;default:scheduled"`
	ScheduleDate   *time.Time `gorm:"column:schedule_date;type:datetime(3)"`
	CurrentKM      uint64     `gorm:"column:current_km;not null;default:0"`
	ServiceInDate  *time.Time `gorm:"column:service_in_date;type:datetime(3)"`
	ServiceOutDate *time.Time `gorm:"column:service_out_date;type:datetime(3)"`
	Cost           float64    `gorm:"column:cost;type:decimal(12,2);not null;default:0"`
	WorkshopName   string     `gorm:"column:workshop_name;type:varchar(255);not null;default:''"`
	Notes          string     `gorm:"column:notes;type:text;not null"`
	CreatedBy      uint64     `gorm:"column:created_by;not null"`
	CreatedAt      time.Time  `gorm:"column:created_at;type:datetime(3);not null;autoCreateTime"`
	UpdatedAt      time.Time  `gorm:"column:updated_at;type:datetime(3);not null;autoUpdateTime"`
	Fleet          fleetV1    `gorm:"foreignKey:FleetID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
}

func (serviceScheduleV1) TableName() string {
	return "service_schedules"
}

func init() {
	register(Migration{
		ID: "000003_create_fleets_and_service_schedules",
		Migrate: func(tx *gorm.DB) error {
			if !tx.Migrator().HasTable(&fleetV1{}) {
				if err := withMySQLTableOptions(tx).Migrator().CreateTable(&fleetV1{}); err != nil {
					return err
				}
			}
			if !tx.Migrator().HasTable(&serviceScheduleV1{}) {
				if err := withMySQLTableOptions(tx).Migrator().CreateTable(&serviceScheduleV1{}); err != nil {
					return err
				}
			}
			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			if tx.Migrator().HasTable(&serviceScheduleV1{}) {
				if err := tx.Migrator().DropTable(&serviceScheduleV1{}); err != nil {
					return err
				}
			}
			if tx.Migrator().HasTable(&fleetV1{}) {
				return tx.Migrator().DropTable(&fleetV1{})
			}
			return nil
		},
	})
}
