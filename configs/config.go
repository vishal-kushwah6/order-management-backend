package configs

import (
	"log"
	"orderManagement/internal/logger"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Server   Server
	Database Database
	Auth     Auth
	Logger   logger.Logger
}

type Auth struct {
	JwtSecret string
}

type Server struct {
	Port               string
	ReadTimeout        time.Duration
	WriteTimeout       time.Duration
	IdleTimeout        time.Duration
	CORSAllowedOrigins []string
}

type Database struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string
}

func Load() *Config {
	// Load .env (optional in prod)
	_ = godotenv.Load()

	cfg := &Config{
		Server: Server{
			Port:               getEnv("PORT", "8080"),
			ReadTimeout:        mustParseDuration("READ_TIMEOUT", "5s"),
			WriteTimeout:       mustParseDuration("WRITE_TIMEOUT", "5s"),
			IdleTimeout:        mustParseDuration("IDLE_TIMEOUT", "60s"),
			CORSAllowedOrigins: getEnvSlice("CORS_ALLOWED_ORIGINS"),
		},
		Database: Database{
			DBHost:     requireEnv("DB_HOST"),
			DBPort:     requireEnv("DB_PORT"),
			DBUser:     requireEnv("DB_USER"),
			DBPassword: requireEnv("DB_PASSWORD"),
			DBName:     requireEnv("DB_NAME"),
			DBSSLMode:  getEnv("DB_SSLMODE", "disable"),
		},

		Auth: Auth{
			JwtSecret: requireEnv("JWT_SECRET"),
		},
	}

	return cfg
}

/* -------------------- Helpers -------------------- */

func requireEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("❌ Missing required environment variable: %s", key)
	}
	return val
}

func getEnv(key, defaultVal string) string {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	return val
}

func mustParseDuration(key, fallback string) time.Duration {
	val := os.Getenv(key)
	if val == "" {
		val = fallback
	}

	d, err := time.ParseDuration(val)
	if err != nil {
		log.Fatalf("❌ Invalid duration for %s: %v", key, err)
	}
	return d
}

func getEnvSlice(key string) []string {
	val := os.Getenv(key)
	if val == "" {
		return []string{}
	}
	return strings.Split(val, ",")
}
