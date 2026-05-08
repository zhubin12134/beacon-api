package config

import "os"

type Config struct {
	AppEnv     string
	HTTPAddr   string
	JWTSecret  string
	JWTIssuer  string
	PGDSN      string
	PromURL    string
	EnableAuth bool
	EnableDB   bool
	EnableProm bool
}

func Load() Config {
	return Config{
		AppEnv:     get("APP_ENV", "dev"),
		HTTPAddr:   get("HTTP_ADDR", ":8080"),
		JWTSecret:  get("JWT_SECRET", "dev-secret"),
		JWTIssuer:  get("JWT_ISSUER", "monitorhub"),
		PGDSN:      get("PG_DSN", ""),
		PromURL:    get("PROM_URL", "http://127.0.0.1:9090"),
		EnableAuth: get("ENABLE_AUTH", "false") == "true",
		EnableDB:   get("ENABLE_DB", "true") == "true",
		EnableProm: get("ENABLE_PROM", "false") == "true",
	}
}

func get(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
