package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"fleet-service/internal/database"
	"fleet-service/migrations"
)

func main() {
	steps := flag.Int("steps", 1, "number of migrations to roll back for the down command")
	timeout := flag.Duration("timeout", 30*time.Second, "maximum duration for running migrations")
	flag.Parse()

	command := "up"
	if flag.NArg() > 0 {
		command = flag.Arg(0)
	}

	cfg, err := database.ConfigFromEnv()
	if err != nil {
		log.Fatalf("load database config: %v", err)
	}

	db, err := database.OpenMySQL(cfg)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("unwrap sql.DB: %v", err)
	}
	defer sqlDB.Close()

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	switch command {
	case "up":
		if err := migrations.Up(ctx, db); err != nil {
			log.Fatalf("migration up failed: %v", err)
		}
		fmt.Println("migrations applied successfully")
	case "down":
		if err := migrations.Down(ctx, db, *steps); err != nil {
			log.Fatalf("migration down failed: %v", err)
		}
		fmt.Println("migration rollback completed successfully")
	case "status":
		statuses, err := migrations.Status(ctx, db)
		if err != nil {
			log.Fatalf("migration status failed: %v", err)
		}
		for _, s := range statuses {
			if s.Applied && s.AppliedAt != nil {
				fmt.Printf("[applied] %s (%s)\n", s.ID, s.AppliedAt.Format(time.RFC3339))
			} else {
				fmt.Printf("[pending] %s\n", s.ID)
			}
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q (use: up, down, status)\n", command)
		os.Exit(2)
	}
}
