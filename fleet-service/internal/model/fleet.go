package model

import "time"

type Fleet struct {
	ID            uint64    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	PlateNumber   string    `gorm:"column:plate_number;type:varchar(20);not null;uniqueIndex:uk_fleets_plate_number" json:"plate_number"`
	Brand         string    `gorm:"column:brand;type:varchar(100);not null" json:"brand"`
	Model         string    `gorm:"column:model;type:varchar(100);not null" json:"model"`
	Year          uint16    `gorm:"column:year;not null" json:"year"`
	Type          string    `gorm:"column:type;type:varchar(20);not null" json:"type"`
	SeatCapacity  uint8     `gorm:"column:seat_capacity;not null" json:"seat_capacity"`
	GarageID      uint64    `gorm:"column:garage_id;not null;index:idx_fleets_garage_id" json:"garage_id"`
	Status        string    `gorm:"column:status;type:varchar(20);not null;default:active" json:"status"`
	OdometerKM    uint64    `gorm:"column:odometer_km;not null;default:0" json:"odometer_km"`
	NextServiceKM uint64    `gorm:"column:next_service_km;not null;default:0" json:"next_service_km"`
	Photos        []string  `gorm:"column:photos;type:json;serializer:json;not null" json:"photos"`
	Description   string    `gorm:"column:description;type:text;not null" json:"description"`
	CreatedAt     time.Time `gorm:"column:created_at;type:datetime(3);not null;autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at;type:datetime(3);not null;autoUpdateTime" json:"updated_at"`
	Garage        Garage    `gorm:"foreignKey:GarageID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"-"`
}

func (Fleet) TableName() string {
	return "fleets"
}
