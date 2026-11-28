package database

import (
	"testing"
)

func TestConfigFromEnvDefaultsAndReadsDatabaseSettings(t *testing.T) {
	t.Setenv("DB_HOST", "")
	t.Setenv("DB_PORT", "")
	t.Setenv("DB_USER", "fleet")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("DB_NAME", "fleet_db")

	config, err := ConfigFromEnv()
	if err != nil {
		t.Fatalf("ConfigFromEnv() error = %v", err)
	}

	if config.Host != "127.0.0.1" || config.Port != "3306" {
		t.Errorf("unexpected defaults: host=%q port=%q", config.Host, config.Port)
	}
	if config.User != "fleet" || config.Password != "secret" || config.Name != "fleet_db" {
		t.Errorf("unexpected credentials/database: user=%q password=%q name=%q", config.User, config.Password, config.Name)
	}
}

func TestConfigFromEnvRequiresUserAndDatabase(t *testing.T) {
	t.Setenv("DB_USER", "")
	t.Setenv("DB_NAME", "")

	_, err := ConfigFromEnv()
	if err == nil {
		t.Fatal("ConfigFromEnv() error = nil, want validation error")
	}
}

func TestOpenMySQLRejectsInvalidPort(t *testing.T) {
	_, err := OpenMySQL(MySQLConfig{
		Host: "127.0.0.1",
		Port: "invalid",
		User: "fleet",
		Name: "fleet_db",
	})
	if err == nil {
		t.Fatal("OpenMySQL() error = nil, want validation error")
	}
}
