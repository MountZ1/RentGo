package model

import "testing"

func TestGarageTableName(t *testing.T) {
	if got := (Garage{}).TableName(); got != "garages" {
		t.Errorf("Garage.TableName() = %q, want %q", got, "garages")
	}
}
