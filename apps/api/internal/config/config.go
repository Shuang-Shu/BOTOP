package config

import (
	"os"
	"path/filepath"
)

type Config struct {
	Addr     string
	DBPath   string
	LogLevel string
}

func Load() Config {
	addr := os.Getenv("API_ADDR")
	if addr == "" {
		addr = ":24657"
	}

	dbPath := os.Getenv("SQLITE_PATH")
	if dbPath == "" {
		dbPath = defaultSQLitePath()
	}

	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}

	return Config{
		Addr:     addr,
		DBPath:   dbPath,
		LogLevel: logLevel,
	}
}

func defaultSQLitePath() string {
	if _, err := os.Stat("apps/api/go.mod"); err == nil {
		return filepath.Clean("apps/api/botop.db")
	}
	if _, err := os.Stat("go.mod"); err == nil {
		return filepath.Clean("botop.db")
	}
	return filepath.Clean("botop.db")
}
