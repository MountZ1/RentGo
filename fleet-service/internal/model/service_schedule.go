package model

import "time"

type ServiceSchedule struct {
	ID             uint64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	FleetID        uint64     `gorm:"column:fleet_id;not null;index:idx_service_schedules_fleet_id" json:"fleet_id"`
	Type           string     `gorm:"column:type;type:varchar(20);not null" json:"type"`
	Status         string     `gorm:"column:status;type:varchar(20);not null;default:scheduled" json:"status"`
	ScheduleDate   *time.Time `gorm:"column:schedule_date;type:datetime(3)" json:"schedule_date,omitempty"`
	CurrentKM      uint64     `gorm:"column:current_km;not null;default:0" json:"current_km"`
	ServiceInDate  *time.Time `gorm:"column:service_in_date;type:datetime(3)" json:"service_in_date,omitempty"`
	ServiceOutDate *time.Time `gorm:"column:service_out_date;type:datetime(3)" json:"service_out_date,omitempty"`
	Cost           float64    `gorm:"column:cost;type:decimal(12,2);not null;default:0" json:"cost"`
	WorkshopName   string     `gorm:"column:workshop_name;type:varchar(255);not null;default:''" json:"workshop_name"`
	Notes          string     `gorm:"column:notes;type:text;not null" json:"notes"`
	CreatedBy      uint64     `gorm:"column:created_by;not null" json:"created_by"`
	CreatedAt      time.Time  `gorm:"column:created_at;type:datetime(3);not null;autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at;type:datetime(3);not null;autoUpdateTime" json:"updated_at"`
	Fleet          Fleet      `gorm:"foreignKey:FleetID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"-"`
}

func (ServiceSchedule) TableName() string {
	return "service_schedules"
}
