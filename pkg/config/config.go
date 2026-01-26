package config

import "os"

type Config struct {
	DB_HOST     string
	DB_PORT     string
	DB_NAME     string
	DB_USER     string
	DB_PASSWORD string
	ServerPort  string
}

func LoadConfig() Config {

	return Config{
		DB_HOST:     getEnv("DB_HOST", "127.0.0.1"),
		DB_PORT:     getEnv("DB_PORT", "5432"),
		DB_NAME:     getEnv("DB_NAME", "applications_db"),
		DB_USER:     getEnv("DB_USER", "postgres"),
		DB_PASSWORD: getEnv("DB_PASSWORD", "1234"),
		ServerPort:  getEnv("SERVER_PORT", "8082"),
	}
}

func getEnv(Key, defaultVal string) string {
	if Value, exists := os.LookupEnv(Key); exists {
		return Value
	}
	return defaultVal
}
