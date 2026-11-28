package database

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"time"

	sqlmysql "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type MySQLConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

func ConfigFromEnv() (MySQLConfig, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return MySQLConfig{}, fmt.Errorf("load .env: %w", err)
	}

	config := MySQLConfig{
		Host:     envOrDefault("DB_HOST", "127.0.0.1"),
		Port:     envOrDefault("DB_PORT", "3306"),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		Name:     os.Getenv("DB_NAME"),
	}

	if err := config.validate(); err != nil {
		return MySQLConfig{}, err
	}

	return config, nil
}

func OpenMySQL(config MySQLConfig) (*gorm.DB, error) {
	if err := config.validate(); err != nil {
		return nil, err
	}

	dsn := sqlmysql.NewConfig()
	dsn.User = config.User
	dsn.Passwd = config.Password
	dsn.Net = "tcp"
	dsn.Addr = net.JoinHostPort(config.Host, config.Port)
	dsn.DBName = config.Name
	dsn.ParseTime = true
	dsn.Loc = time.Local
	dsn.Params = map[string]string{"charset": "utf8mb4"}

	db, err := gorm.Open(gormmysql.New(gormmysql.Config{DSN: dsn.FormatDSN()}), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open MySQL database: %w", err)
	}

	return db, nil
}

func (config MySQLConfig) validate() error {
	if config.Host == "" {
		return fmt.Errorf("DB_HOST must not be empty")
	}
	if config.User == "" {
		return fmt.Errorf("DB_USER must not be empty")
	}
	if config.Name == "" {
		return fmt.Errorf("DB_NAME must not be empty")
	}

	port, err := strconv.Atoi(config.Port)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("DB_PORT must be a number between 1 and 65535")
	}

	return nil
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
