package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fleet-service/internal/model"

	"github.com/gin-gonic/gin"
)

func TestValidateGarage(t *testing.T) {
	garage := &model.Garage{
		Name:       "Central",
		Province:   "West Java",
		City:       "Bandung",
		Address:    "Jl. Merdeka",
		PostalCode: "40111",
	}
	if err := validateGarage(garage); err != nil {
		t.Fatalf("validateGarage() error = %v", err)
	}
	if garage.Status != "active" {
		t.Fatalf("default status = %q, want active", garage.Status)
	}

	garage.Status = "paused"
	if err := validateGarage(garage); err == nil {
		t.Fatal("expected invalid garage status to fail")
	}
}

func TestValidateFleet(t *testing.T) {
	fleet := &model.Fleet{
		PlateNumber:  "B 1234 ABC",
		Brand:        "Toyota",
		Model:        "Avanza",
		Year:         2024,
		Type:         "car",
		SeatCapacity: 7,
		GarageID:     1,
	}
	if err := validateFleet(fleet); err != nil {
		t.Fatalf("validateFleet() error = %v", err)
	}
	if fleet.Status != "active" || fleet.Photos == nil {
		t.Fatalf("defaults were not applied: status=%q photos=%v", fleet.Status, fleet.Photos)
	}

	fleet.Type = "van"
	if err := validateFleet(fleet); err == nil || !strings.Contains(err.Error(), "type") {
		t.Fatalf("invalid type error = %v, want type validation error", err)
	}
}

func TestValidateServiceSchedule(t *testing.T) {
	schedule := &model.ServiceSchedule{
		FleetID:   1,
		Type:      "routine",
		CreatedBy: 2,
	}
	if err := validateServiceSchedule(schedule); err != nil {
		t.Fatalf("validateServiceSchedule() error = %v", err)
	}
	if schedule.Status != "scheduled" {
		t.Fatalf("default status = %q, want scheduled", schedule.Status)
	}

	schedule.Status = "pending"
	if err := validateServiceSchedule(schedule); err == nil {
		t.Fatal("expected invalid service status to fail")
	}
}

func TestVersionedAPIRejectsInvalidFleetBeforeDatabaseAccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := New(nil)
	body := `{"plate_number":"B 1234 ABC","brand":"Toyota","model":"Avanza","year":2024,"type":"truck","seat_capacity":7,"garage_id":1}`
	request := httptest.NewRequest(http.MethodPost, "/api/v1/fleets", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "type must be car or motorbike") {
		t.Fatalf("versioned API response = %d %q", response.Code, response.Body.String())
	}

	unversioned := httptest.NewRecorder()
	router.ServeHTTP(unversioned, httptest.NewRequest(http.MethodGet, "/api/fleets", nil))
	if unversioned.Code != http.StatusNotFound {
		t.Fatalf("unversioned route status = %d, want 404", unversioned.Code)
	}
}
