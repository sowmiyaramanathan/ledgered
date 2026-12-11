package postgres

import (
	"database/sql"
	"ledgerd/internal/config"
	"ledgerd/internal/entities"
	"log/slog"
	"net/url"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect(config *config.Config) (db *gorm.DB, sqlDB *sql.DB, err error) {
	logLevel := logger.Info
	sslMode := "disable"

	if config.Env == "PROD" {
		logLevel = logger.Warn
		sslMode = "require"
	}

	// Parse the DB URL safely
	parsedURL, err := url.Parse(config.DbURL)
	if err != nil {
		slog.Warn("error parsing db url", "error", err)
		return nil, nil, err
	}

	// Append sslmode to query parameters
	query := parsedURL.Query()
	query.Set("sslmode", sslMode)
	parsedURL.RawQuery = query.Encode()

	db, err = gorm.Open(postgres.Open(parsedURL.String()), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		slog.Warn("failed creating db connection", "error", err)
		return nil, nil, err
	}

	db.AutoMigrate(
		&entities.Account{},
		&entities.Entry{},
		&entities.Transaction{},
		&entities.Event{},
	)

	sqlDB, err = db.DB()
	if err != nil {
		slog.Warn("failed getting database connection pool", "error", err)
		os.Exit(1)
	}

	return
}
