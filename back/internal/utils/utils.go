package utils

import (
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"
)

const (
	PortEnvironmentKey = "PORT"
	DefaultPort        = "8080"
	minPortNumber      = 1
	maxPortNumber      = 65535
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
	if key == PortEnvironmentKey {
		if port, err := strconv.Atoi(value); err != nil || port < minPortNumber || port > maxPortNumber {
			return fallback
		}
	}
	return value
}
