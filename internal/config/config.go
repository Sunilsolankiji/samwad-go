package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTPAddr        string
	ShutdownTimeout time.Duration
	LogLevel        string
}

// Load reads configuration from environment variables with sane defaults.
// Supported:
// - HTTP_ADDR (default ":8080")
// - SHUTDOWN_TIMEOUT (default "10s")
// - LOG_LEVEL (debug|info|warn|error; default "info")
// Backward-compatibility:
// - SANDES_ADDR as a fallback for HTTP_ADDR if set.
func Load() Config {
	addr := getEnv("HTTP_ADDR", "")
	if addr == "" {
		addr = getEnv("SANDES_ADDR", ":8080")
	}

	return Config{
		HTTPAddr:        addr,
		ShutdownTimeout: parseDuration(getEnv("SHUTDOWN_TIMEOUT", "10s"), 10*time.Second),
		LogLevel:        getEnv("LOG_LEVEL", "info"),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func parseDuration(s string, def time.Duration) time.Duration {
	d, err := time.ParseDuration(s)
	if err == nil {
		return d
	}
	// allow plain seconds as integer fallback, e.g. "15"
	if sec, err2 := strconv.Atoi(s); err2 == nil && sec >= 0 {
		return time.Duration(sec) * time.Second
	}
	return def
}
