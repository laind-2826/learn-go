package utils

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type DBConfig struct {
	Host         string
	Port         string
	User         string
	Password     string
	Name         string
	MaxOpenConns int
	MaxIdleConns int
	MaxLifetime  time.Duration
	MaxIdleTime  time.Duration
}

func LoadDBConfig() (*DBConfig, error) {
	_ = godotenv.Load() // không panic, để dùng env ngoài Docker

	maxOpen, _ := strconv.Atoi(getEnv("DB_MAX_OPEN_CONNS", "25"))
	maxIdle, _ := strconv.Atoi(getEnv("DB_MAX_IDLE_CONNS", "10"))
	maxLife, _ := strconv.Atoi(getEnv("DB_CONN_MAX_LIFETIME", "300"))
	maxIdleTime, _ := strconv.Atoi(getEnv("DB_CONN_MAX_IDLE_TIME", "120"))

	return &DBConfig{
		Host:         getEnv("DB_HOST", "127.0.0.1"),
		Port:         getEnv("DB_PORT", "3306"),
		User:         getEnv("DB_USER", "root"),
		Password:     getEnv("DB_PASSWORD", ""),
		Name:         getEnv("DB_NAME", ""),
		MaxOpenConns: maxOpen,
		MaxIdleConns: maxIdle,
		MaxLifetime:  time.Duration(maxLife) * time.Second,
		MaxIdleTime:  time.Duration(maxIdleTime) * time.Second,
	}, nil
}

func (c *DBConfig) DSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true&timeout=5s&readTimeout=5s&writeTimeout=5s",
		c.User, c.Password, c.Host, c.Port, c.Name,
	)
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
