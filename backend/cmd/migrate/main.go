package main

import (
	"context"
	"fmt"

	"github.com/jinang/mvp-backend/internal/config"
	"github.com/jinang/mvp-backend/internal/model"
	"github.com/jinang/mvp-backend/internal/service/node"
	"github.com/jinang/mvp-backend/internal/service/pouch"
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
		&model.UserPreferences{},
		&model.Contact{},
		&model.CalendarNode{},
		&model.Pouch{},
		&model.PouchFavorite{},
		&model.PouchTemplate{},
		&model.ShareLog{},
		&model.DuoPouch{},
		&model.ExportJob{},
		&model.QuotaHistory{},
		&model.Event{},
	); err != nil {
		panic(err)
	}

	// Seed system calendar nodes (holidays, solar terms, finance events).
	svc := node.New(db, nil)
	if err := svc.SeedSystemNodes(context.Background(), 2026); err != nil {
		panic(err)
	}

	// Seed daily pouch templates.
	pouchGen := pouch.NewDailyGenerator(db, nil, nil)
	if err := pouchGen.SeedDailyTemplates(context.Background()); err != nil {
		panic(err)
	}

	// Seed special pouch templates.
	specialGen := pouch.NewSpecialGenerator(db, nil, nil)
	if err := specialGen.SeedSpecialTemplates(context.Background()); err != nil {
		panic(err)
	}

	fmt.Println("migrate done + nodes + templates seeded")
}
