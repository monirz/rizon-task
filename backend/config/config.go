package config

import "os"

type Config struct {
	Port           string
	DBPath         string
	JWTSecret      string
	TokenExpiryMin int
	AppURL         string
	SlackWebhook   string
	ExpoHost       string // For Expo Go deep links (e.g., "192.168.1.104:8081")
}

func NewConfig() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./rizon.db"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "dev-secret-change-in-production"
	}

	appURL := os.Getenv("APP_URL")
	if appURL == "" {
		appURL = "http://localhost:8080"
	}

	expoHost := os.Getenv("EXPO_HOST")
	if expoHost == "" {
		expoHost = "192.168.1.104:8081" // Default, update with your IP
	}

	return &Config{
		Port:           port,
		DBPath:         dbPath,
		JWTSecret:      jwtSecret,
		TokenExpiryMin: 15,
		AppURL:         appURL,
		SlackWebhook:   os.Getenv("SLACK_WEBHOOK"),
		ExpoHost:       expoHost,
	}
}
