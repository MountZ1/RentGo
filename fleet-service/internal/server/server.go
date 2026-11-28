package server

import (
	"errors"
	"log"
	"net/http"
	"net/mail"
	"strconv"
	"strings"

	"fleet-service/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func New(db *gorm.DB) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := router.Group("/api/v1")
	registerCRUD(api, "/garages", db, func() *model.Garage { return &model.Garage{} }, validateGarage,
		[]string{"Name", "Code", "Province", "City", "Address", "PostalCode", "Latitude", "Longitude", "Status", "Phone", "Email"})
	registerCRUD(api, "/fleets", db, func() *model.Fleet { return &model.Fleet{} }, validateFleet,
		[]string{"PlateNumber", "Brand", "Model", "Year", "Type", "SeatCapacity", "GarageID", "Status", "OdometerKM", "NextServiceKM", "Photos", "Description"})
	registerCRUD(api, "/service-schedules", db, func() *model.ServiceSchedule { return &model.ServiceSchedule{} }, validateServiceSchedule,
		[]string{"FleetID", "Type", "Status", "ScheduleDate", "CurrentKM", "ServiceInDate", "ServiceOutDate", "Cost", "WorkshopName", "Notes", "CreatedBy"})
	return router
}

func registerCRUD[T any](
	api *gin.RouterGroup,
	path string,
	db *gorm.DB,
	newModel func() *T,
	validate func(*T) error,
	updateFields []string,
) {
	resource := api.Group(path)
	resource.GET("", func(c *gin.Context) {
		items := make([]T, 0)
		if err := db.Order("id ASC").Find(&items).Error; err != nil {
			writeError(c, http.StatusInternalServerError, "could not list records")
			return
		}
		c.JSON(http.StatusOK, items)
	})

	resource.POST("", func(c *gin.Context) {
		item := newModel()
		if err := c.ShouldBindJSON(item); err != nil {
			writeError(c, http.StatusBadRequest, "invalid JSON body: "+err.Error())
			return
		}
		if err := validate(item); err != nil {
			writeError(c, http.StatusBadRequest, err.Error())
			return
		}
		if err := db.Create(item).Error; err != nil {
			writeDatabaseError(c, err)
			return
		}
		c.JSON(http.StatusCreated, item)
	})

	resource.GET("/:id", func(c *gin.Context) {
		id, ok := parseID(c)
		if !ok {
			return
		}
		item := newModel()
		if err := db.First(item, id).Error; err != nil {
			writeLookupError(c, err)
			return
		}
		c.JSON(http.StatusOK, item)
	})

	resource.PUT("/:id", func(c *gin.Context) {
		id, ok := parseID(c)
		if !ok {
			return
		}
		item := newModel()
		if err := db.First(item, id).Error; err != nil {
			writeLookupError(c, err)
			return
		}
		updated := newModel()
		if err := c.ShouldBindJSON(updated); err != nil {
			writeError(c, http.StatusBadRequest, "invalid JSON body: "+err.Error())
			return
		}
		if err := validate(updated); err != nil {
			writeError(c, http.StatusBadRequest, err.Error())
			return
		}
		result := db.Model(item).Where("id = ?", id).Select(updateFields).Updates(updated)
		if result.Error != nil {
			writeDatabaseError(c, result.Error)
			return
		}
		if err := db.First(item, id).Error; err != nil {
			writeLookupError(c, err)
			return
		}
		c.JSON(http.StatusOK, item)
	})

	resource.DELETE("/:id", func(c *gin.Context) {
		id, ok := parseID(c)
		if !ok {
			return
		}
		result := db.Delete(newModel(), id)
		if result.Error != nil {
			writeDatabaseError(c, result.Error)
			return
		}
		if result.RowsAffected == 0 {
			writeError(c, http.StatusNotFound, "record not found")
			return
		}
		c.Status(http.StatusNoContent)
	})
}

func validateGarage(garage *model.Garage) error {
	if strings.TrimSpace(garage.Name) == "" || strings.TrimSpace(garage.Province) == "" ||
		strings.TrimSpace(garage.City) == "" || strings.TrimSpace(garage.Address) == "" ||
		strings.TrimSpace(garage.PostalCode) == "" {
		return errors.New("name, province, city, address, and postal_code are required")
	}
	if garage.Status == "" {
		garage.Status = "active"
	}
	if garage.Status != "active" && garage.Status != "inactive" {
		return errors.New("status must be active or inactive")
	}
	if garage.Latitude != nil && (*garage.Latitude < -90 || *garage.Latitude > 90) {
		return errors.New("latitude must be between -90 and 90")
	}
	if garage.Longitude != nil && (*garage.Longitude < -180 || *garage.Longitude > 180) {
		return errors.New("longitude must be between -180 and 180")
	}
	if garage.Email != nil && *garage.Email != "" {
		if _, err := mail.ParseAddress(*garage.Email); err != nil {
			return errors.New("email must be a valid email address")
		}
	}
	return nil
}

func validateFleet(fleet *model.Fleet) error {
	if strings.TrimSpace(fleet.PlateNumber) == "" || strings.TrimSpace(fleet.Brand) == "" ||
		strings.TrimSpace(fleet.Model) == "" || fleet.Year == 0 || fleet.GarageID == 0 || fleet.SeatCapacity == 0 {
		return errors.New("plate_number, brand, model, year, seat_capacity, and garage_id are required")
	}
	if fleet.Type != "car" && fleet.Type != "motorbike" {
		return errors.New("type must be car or motorbike")
	}
	if fleet.Status == "" {
		fleet.Status = "active"
	}
	if fleet.Status != "active" && fleet.Status != "inactive" && fleet.Status != "maintenance" {
		return errors.New("status must be active, inactive, or maintenance")
	}
	if fleet.Photos == nil {
		fleet.Photos = []string{}
	}
	return nil
}

func validateServiceSchedule(schedule *model.ServiceSchedule) error {
	if schedule.FleetID == 0 || schedule.CreatedBy == 0 {
		return errors.New("fleet_id and created_by are required")
	}
	if schedule.Type != "routine" && schedule.Type != "repair" && schedule.Type != "inspection" {
		return errors.New("type must be routine, repair, or inspection")
	}
	if schedule.Status == "" {
		schedule.Status = "scheduled"
	}
	if schedule.Status != "scheduled" && schedule.Status != "in_progress" &&
		schedule.Status != "completed" && schedule.Status != "cancelled" {
		return errors.New("status must be scheduled, in_progress, completed, or cancelled")
	}
	if schedule.Cost < 0 {
		return errors.New("cost must not be negative")
	}
	if schedule.ServiceInDate != nil && schedule.ServiceOutDate != nil &&
		schedule.ServiceOutDate.Before(*schedule.ServiceInDate) {
		return errors.New("service_out_date must not be before service_in_date")
	}
	return nil
}

func parseID(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		writeError(c, http.StatusBadRequest, "id must be a positive integer")
		return 0, false
	}
	return id, true
}

func writeLookupError(c *gin.Context, err error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(c, http.StatusNotFound, "record not found")
		return
	}
	writeDatabaseError(c, err)
}

func writeDatabaseError(c *gin.Context, err error) {
	message := "database operation failed"
	status := http.StatusInternalServerError
	if strings.Contains(strings.ToLower(err.Error()), "duplicate") ||
		strings.Contains(strings.ToLower(err.Error()), "unique") {
		status = http.StatusConflict
		message = "record conflicts with an existing record"
	}
	if status == http.StatusInternalServerError {
		log.Printf("database operation failed: %v", err)
	}
	writeError(c, status, message)
}

func writeError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}
