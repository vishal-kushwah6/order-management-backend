package database

import (
	"fmt"
	"log"
	"orderManagement/configs"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func ConnectPostgres(cfg *configs.Config) (*sqlx.DB, error) {
	dbCfg := cfg.Database

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		dbCfg.DBHost,
		dbCfg.DBPort,
		dbCfg.DBUser,
		dbCfg.DBPassword,
		dbCfg.DBName,
		dbCfg.DBSSLMode,
	)

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		return nil, err
	}

	// Connection pool tuning (IMPORTANT)
	db.SetMaxOpenConns(25) // max concurrent connections
	db.SetMaxIdleConns(10) // idle connections
	db.SetConnMaxLifetime(30 * time.Minute)

	// Verify connection explicitly
	if err := db.Ping(); err != nil {
		return nil, err
	}

	log.Println("✅ PostgreSQL connected successfully")
	return db, nil
}
