package config

import "os"

type Config struct {
	AppEnv              string
	HTTPAddr            string
	DatabaseURL         string
	MinIOEndpoint       string
	MinIOPublicEndpoint string
	MinIOAccessKey      string
	MinIOSecretKey      string
	MinIOUseSSL         bool
	MinIORegion         string
	MediaBucket         string
}

func Load() Config {
	return Config{
		AppEnv:              envOrDefault("APP_ENV", "local"),
		HTTPAddr:            envOrDefault("HTTP_ADDR", ":8080"),
		DatabaseURL:         os.Getenv("DATABASE_URL"),
		MinIOEndpoint:       envOrDefault("MINIO_ENDPOINT", "localhost:9000"),
		MinIOPublicEndpoint: envOrDefault("MINIO_PUBLIC_ENDPOINT", envOrDefault("MINIO_ENDPOINT", "localhost:9000")),
		MinIOAccessKey:      envOrDefault("MINIO_ACCESS_KEY", "minioadmin"),
		MinIOSecretKey:      envOrDefault("MINIO_SECRET_KEY", "minioadmin"),
		MinIOUseSSL:         envBool("MINIO_USE_SSL", false),
		MinIORegion:         envOrDefault("MINIO_REGION", "us-east-1"),
		MediaBucket:         envOrDefault("MEDIA_BUCKET", "menu-media"),
	}
}

func envOrDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func envBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value == "1" || value == "true" || value == "TRUE"
}
