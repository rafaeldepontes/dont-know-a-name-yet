package main

import (
	"testing"

	"github.com/rafaeldepontes/back/internal/utils"
)

func TestEnvOrDefault(t *testing.T) {
	t.Setenv(utils.PortEnvironmentKey, "9090")
	if got := utils.EnvOrDefault(utils.PortEnvironmentKey, utils.DefaultPort); got != "9090" {
		t.Fatalf("expected configured port, got %q", got)
	}

	t.Setenv(utils.PortEnvironmentKey, "invalid")
	if got := utils.EnvOrDefault(utils.PortEnvironmentKey, utils.DefaultPort); got != utils.DefaultPort {
		t.Fatalf("expected fallback port, got %q", got)
	}
}
