package config

import "os"

// Config berisi konfigurasi aplikasi dari environment variable.
type Config struct {
	Port     string
	DBPath   string
	APIToken string
}

// Load membaca konfigurasi dari environment dengan default yang aman untuk lokal.
func Load() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "data/wa.db"
	}
	return Config{
		Port:     port,
		DBPath:   dbPath,
		APIToken: os.Getenv("API_TOKEN"),
	}
}
