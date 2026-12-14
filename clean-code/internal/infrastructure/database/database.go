package database

import (
	"fmt"
	"strings"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"clean-code/internal/adapter/repository"
)

// NewConnection opens a GORM database connection for the configured driver ("postgres" or "sqlite").
func NewConnection(driver, dsn string) (*gorm.DB, error) {
	var dialector gorm.Dialector

	switch strings.ToLower(strings.TrimSpace(driver)) {
	case "postgres", "postgresql":
		dialector = postgres.Open(dsn)
	case "sqlite", "sqlite3":
		dialector = sqlite.Open(dsn)
	default:
		return nil, fmt.Errorf("unsupported DB_DRIVER %q: expected 'postgres' or 'sqlite'", driver)
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("connect database (%s): %w", driver, err)
	}

	return db, nil
}

// AutoMigrate runs GORM schema migrations for all persistence models.
func AutoMigrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&repository.UserModel{},
		&repository.DataModel{},
	); err != nil {
		return fmt.Errorf("auto-migrate schema: %w", err)
	}
	return nil
}
