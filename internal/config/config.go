package config

import "os"

type Config struct {
	Port         string
	StoragePath  string
	DBPath       string
	DeviceName   string
}

func Load() Config {
	return Config{
		Port:         getEnv("PORT", "8080"),
		StoragePath:  getEnv("STORAGE_PATH", "storage"),
		DBPath:       getEnv("DB_PATH", "db.sqlite"),
		DeviceName:   getEnv("DEVICE_NAME", "device"),
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}