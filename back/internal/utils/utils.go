package utils

import (
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"
)

const (
	PortEnvironmentKey        = "PORT"
	DatabaseURLEnvironmentKey = "DATABASE_URL"
	DefaultPort               = "8080"
	minPortNumber             = 1
	maxPortNumber             = 65535
)

func NewLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, nil))
}

func RequestLogger(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		logger.Info("request completed", "method", r.Method, "path", r.URL.Path, "duration_ms", time.Since(started).Milliseconds())
	})
}

func EnvOrDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	if err := validate(key, value); err != nil {
		return fallback
	}
	return value
}

func validate(key, value string) error {
	if key != PortEnvironmentKey {
		return nil
	}
	port, err := strconv.Atoi(value)
	if err != nil || port < minPortNumber || port > maxPortNumber {
		return ErrInvalidPortValue
	}
	return nil
}
