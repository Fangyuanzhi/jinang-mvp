package main

import (
	"fmt"

	"github.com/jinang/mvp-backend/internal/config"
	"github.com/jinang/mvp-backend/internal/model"
	"github.com/jinang/mvp-backend/internal/store"
)

// Runs GORM AutoMigrate against the configured MySQL.
// Usage: go run ./cmd/migrate
func main() {
	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		panic(err)
	}
	db, err := store.NewMySQL(cfg.MySQL)
	if err != nil {
		panic(err)
	}
	if err := db.AutoMigrate(
		&model.User{},
		&model.Contact{},
		&model.CalendarNode{},
		&model.Pouch{},
		&model.ShareLog{},
	); err != nil {
		panic(err)
	}
	fmt.Println("migrate done")
}
