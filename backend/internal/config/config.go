package config

import (
	"os"
	"strconv"
)

type Config struct {
	BackendAddr           string
	DSN                   string
	ObjectStorageEndpoint string
	ObjectStorageBucket   string
	OwnerToken            string
	RedisAddr             string
	RedisPassword         string
	RedisDB               int
	RedisKeyPrefix        string
	RedisTTLSeconds       int
}

func Load() Config {
	cfg := Config{
		BackendAddr:           getOrDefault("BACKEND_ADDR", ":8080"),
		DSN:                   getOrDefault("DB_DSN", ""),
		ObjectStorageEndpoint: getOrDefault("OBJECT_STORAGE_ENDPOINT", ""),
		ObjectStorageBucket:   getOrDefault("OBJECT_STORAGE_BUCKET", ""),
		OwnerToken:            getOrDefault("OWNER_TOKEN", "local-owner-token"),
		RedisAddr:             getOrDefault("REDIS_ADDR", "localhost:6379"),
		RedisPassword:         getOrDefault("REDIS_PASSWORD", ""),
		RedisDB:               getOrDefaultInt("REDIS_DB", 0),
		RedisKeyPrefix:        getOrDefault("REDIS_KEY_PREFIX", "showcase"),
		RedisTTLSeconds:       getOrDefaultInt("REDIS_TTL_SECONDS", 300),
	}
	return cfg
}

func getOrDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getOrDefaultInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
