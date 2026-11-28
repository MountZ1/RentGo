package model

import (
	"fmt"
	"time"

	"fleet-service/pkg/sluggable"
	"gorm.io/gorm"
)

const garageCodeMaxLength = 255

// Garage represents a rental branch/garage location.
type Garage struct {
	ID         uint64         `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name       string         `gorm:"column:name;type:varchar(255);not null" json:"name"`
	Code       string         `gorm:"column:code;type:varchar(255);not null;uniqueIndex:uk_garages_code" json:"code"`
	Province   string         `gorm:"column:province;type:varchar(100);not null;index:idx_garages_province_city,priority:1" json:"province"`
	City       string         `gorm:"column:city;type:varchar(100);not null;index:idx_garages_province_city,priority:2" json:"city"`
	Address    string         `gorm:"column:address;type:text;not null" json:"address"`
	PostalCode string         `gorm:"column:postal_code;type:varchar(20);not null" json:"postal_code"`
	Latitude   *float64       `gorm:"column:latitude;type:decimal(10,7)" json:"latitude,omitempty"`
	Longitude  *float64       `gorm:"column:longitude;type:decimal(10,7)" json:"longitude,omitempty"`
	Status     string         `gorm:"column:status;type:varchar(20);not null;default:active" json:"status"`
	Phone      string         `gorm:"column:phone;type:varchar(30);not null;default:''" json:"phone"`
	Email      *string        `gorm:"column:email;type:varchar(255)" json:"email,omitempty"`
	CreatedAt  time.Time      `gorm:"column:created_at;type:datetime(3);not null;autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time      `gorm:"column:updated_at;type:datetime(3);not null;autoUpdateTime" json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"column:deleted_at;type:datetime(3);index:idx_garages_deleted_at" json:"deleted_at,omitempty"`
}

// TableName returns the database table name for Garage.
func (Garage) TableName() string {
	return "garages"
}

// BeforeCreate ensures Code is populated with a unique slug before inserting.
func (g *Garage) BeforeCreate(tx *gorm.DB) error {
	ctx := tx.Statement.Context

	if g.Code != "" {
		normalized := sluggable.Slugify(g.Code, sluggable.WithMaxLength(garageCodeMaxLength))
		if normalized == "" {
			return fmt.Errorf("garage code %q produces an empty slug", g.Code)
		}
		g.Code = normalized
		return nil
	}

	code, err := sluggable.UniqueGORM(
		ctx,
		tx,
		&Garage{},
		"code",
		g.Name,
		sluggable.WithMaxLength(garageCodeMaxLength),
	)
	if err != nil {
		return fmt.Errorf("generate unique garage code: %w", err)
	}
	g.Code = code
	return nil
}

// BeforeUpdate normalizes Code if it is explicitly updated.
func (g *Garage) BeforeUpdate(tx *gorm.DB) error {
	if !tx.Statement.Changed("Code") || g.Code == "" {
		return nil
	}

	normalized := sluggable.Slugify(g.Code, sluggable.WithMaxLength(garageCodeMaxLength))
	if normalized == "" {
		return fmt.Errorf("garage code %q produces an empty slug", g.Code)
	}
	g.Code = normalized
	return nil
}
