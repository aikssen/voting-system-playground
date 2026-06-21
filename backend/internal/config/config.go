package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port         string
	DBPath       string
	JWTSecret    []byte
	JWTExpiry    time.Duration
	LogLevel     string
	CORSOrigin   string
	BcryptCost   int
	BodyLimitKiB int
	RateBurst    int
	RateRefill   time.Duration
	ShutdownWait time.Duration
}

func Load() (*Config, error) {
	c := &Config{
		Port:         getenv("PORT", "3000"),
		DBPath:       getenv("DB_PATH", "/data/soundflow.db"),
		LogLevel:     getenv("LOG_LEVEL", "info"),
		CORSOrigin:   getenv("CORS_ORIGIN", "http://localhost:5173"),
		BcryptCost:   getenvInt("BCRYPT_COST", 12),
		BodyLimitKiB: getenvInt("BODY_LIMIT_KIB", 16),
		RateBurst:    getenvInt("RATE_BURST", 10),
		RateRefill:   time.Duration(getenvInt("RATE_REFILL_SECONDS", 2)) * time.Second,
		ShutdownWait: time.Duration(getenvInt("SHUTDOWN_WAIT_SECONDS", 15)) * time.Second,
	}

	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		return nil, errors.New("JWT_SECRET must be set and at least 32 bytes")
	}
	c.JWTSecret = []byte(secret)

	expiryHours := getenvInt("JWT_EXPIRY_HOURS", 24)
	c.JWTExpiry = time.Duration(expiryHours) * time.Hour

	if c.BcryptCost < 4 || c.BcryptCost > 31 {
		return nil, fmt.Errorf("BCRYPT_COST must be between 4 and 31, got %d", c.BcryptCost)
	}
	return c, nil
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func getenvInt(k string, def int) int {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}
