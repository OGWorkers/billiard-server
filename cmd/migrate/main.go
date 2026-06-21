package main

import (
	"billiard-server/config"
	"billiard-server/internal/database"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func usage() {
	fmt.Println("Usage: go run ./cmd/migrate [up|schema|data|seed]")
	fmt.Println("  up     - schema + data migrations + seed")
	fmt.Println("  schema - schema migrations only")
	fmt.Println("  data   - data migrations only")
	fmt.Println("  seed   - seed defaults only")
}

func main() {
	_ = godotenv.Load()

	cfg := config.Load()
	db := database.NewPostgres(cfg.DatabaseDSN, database.PoolConfig{
		MaxOpenConns:    cfg.DBMaxOpenConns,
		MaxIdleConns:    cfg.DBMaxIdleConns,
		ConnMaxLifetime: cfg.DBConnMaxLifetime,
		ConnMaxIdleTime: cfg.DBConnMaxIdleTime,
	})

	command := "up"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	switch command {
	case "up":
		if err := database.AutoMigrateModels(db); err != nil {
			log.Fatal(err)
		}
		if err := database.RunDataMigrations(db); err != nil {
			log.Fatal(err)
		}
		if err := database.SeedDefaults(db); err != nil {
			log.Fatal(err)
		}
	case "schema":
		if err := database.AutoMigrateModels(db); err != nil {
			log.Fatal(err)
		}
	case "data":
		if err := database.RunDataMigrations(db); err != nil {
			log.Fatal(err)
		}
	case "seed":
		if err := database.SeedDefaults(db); err != nil {
			log.Fatal(err)
		}
	default:
		usage()
		os.Exit(1)
	}

	fmt.Printf("Migration command %q completed successfully\n", command)
}
