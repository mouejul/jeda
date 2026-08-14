// Package config handles environment variable loading and application configuration.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port              string
	DatabaseURL       string
	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLifetime time.Duration
	RedisAddr         string
	JWTSecret         string
	JWTAccessTTL      time.Duration
	JWTRefreshTTL     time.Duration
	S3Endpoint        string
	S3Bucket          string
	S3AccessKey       string
	S3SecretKey       string
	RadarPresenceTTL  time.Duration
	LogLevel          string
}

func Load() (*Config, error) {
	dbMaxOpenConns, _ := strconv.Atoi(getEnv("DB_MAX_OPEN_CONNS", "25"))
	dbMaxIdleConns, _ := strconv.Atoi(getEnv("DB_MAX_IDLE_CONNS", "25"))
	dbConnMaxLifetime, _ := time.ParseDuration(getEnv("DB_CONN_MAX_LIFETIME", "5m"))
	jwtAccessTTL, _ := time.ParseDuration(getEnv("JWT_ACCESS_TTL", "15m"))
	jwtRefreshTTL, _ := time.ParseDuration(getEnv("JWT_REFRESH_TTL", "168h"))
	radarPresenceTTL, _ := time.ParseDuration(getEnv("RADAR_PRESENCE_TTL", "10m"))

	cfg := &Config{
		Port:              getEnv("PORT", "8080"),
		DatabaseURL:       getEnvRequired("DATABASE_URL"),
		DBMaxOpenConns:    dbMaxOpenConns,
		DBMaxIdleConns:    dbMaxIdleConns,
		DBConnMaxLifetime: dbConnMaxLifetime,
		RedisAddr:         getEnv("REDIS_ADDR", "localhost:6379"),
		JWTSecret:         getEnvRequired("JWT_SECRET"),
		JWTAccessTTL:      jwtAccessTTL,
		JWTRefreshTTL:     jwtRefreshTTL,
		S3Endpoint:        getEnv("S3_ENDPOINT", "localhost:9000"),
		S3Bucket:          getEnv("S3_BUCKET", "jeda-media"),
		S3AccessKey:       getEnvRequired("S3_ACCESS_KEY"),
		S3SecretKey:       getEnvRequired("S3_SECRET_KEY"),
		RadarPresenceTTL:  radarPresenceTTL,
		LogLevel:          getEnv("LOG_LEVEL", "info"),
	}

	if cfg.DatabaseURL == "" || cfg.JWTSecret == "" {
		return nil, fmt.Errorf("missing required environment variables")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func getEnvRequired(key string) string {
	return os.Getenv(key)
}
