package config

import (
	"os"
)

type Config struct {
	KeycloakIssuerURL        string
	KeycloakIssuerURLPublic  string
	KeycloakClientUIID       string
	KeycloakClientAPIID      string
	KeycloakClientAPISecret  string
	OpenAIAPIKey             string
	OpenAIModel              string
	NMTServiceURL            string
	SessionSecret            string
	LogLevel                 string
	Port                     string
}

func Load() (*Config, error) {
	cfg := &Config{
		KeycloakIssuerURL:       getEnv("KEYCLOAK_ISSUER_URL", "http://keycloak:8080/realms/demo"),
		KeycloakIssuerURLPublic: getEnv("KEYCLOAK_ISSUER_URL_PUBLIC", "http://localhost:18080/realms/demo"),
		KeycloakClientUIID:      getEnv("KEYCLOAK_CLIENT_UI_ID", "translator-ui"),
		KeycloakClientAPIID:     getEnv("KEYCLOAK_CLIENT_API_ID", "translator-api"),
		KeycloakClientAPISecret: getEnv("KEYCLOAK_CLIENT_API_SECRET", ""),
		OpenAIAPIKey:            getEnv("OPENAI_API_KEY", ""),
		OpenAIModel:              getEnv("OPENAI_MODEL", "gpt-4o-mini"),
		NMTServiceURL:            getEnv("NMT_SERVICE_URL", "http://nmt-service:8001"),
		SessionSecret:            getEnv("SESSION_SECRET", "dev-secret-change-in-production"),
		LogLevel:                 getEnv("LOG_LEVEL", "info"),
		Port:                     getEnv("PORT", "8080"),
	}
	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

