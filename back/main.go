package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rafaeldepontes/back/internal/application"
	"github.com/rafaeldepontes/back/internal/persistence/postgres"
	"github.com/rafaeldepontes/back/internal/routes"
	"github.com/rafaeldepontes/back/internal/utils"
)

const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second
	writeTimeout      = 10 * time.Second
	idleTimeout       = 60 * time.Second
	shutdownTimeout   = 10 * time.Second
)

func main() {
	logger := utils.NewLogger()
	port := utils.EnvOrDefault(utils.PortEnvironmentKey, utils.DefaultPort)
	app := application.New(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	databaseURL := utils.EnvOrDefault(utils.DatabaseURLEnvironmentKey, "")
	if databaseURL != "" {
		pool, err := postgres.NewPool(ctx, databaseURL)
		if err != nil {
			logger.Error(utils.MessageDatabaseConnectionFailed, "error", err)
			os.Exit(1)
		}
		defer pool.Close()

		if err := postgres.RunMigrations(ctx, pool); err != nil {
			logger.Error(utils.MessageMigrationsFailed, "error", err)
			os.Exit(1)
		}
		app.TransferService = postgres.NewTransferRepository(pool)
	}

	mux := http.NewServeMux()
	routes.Register(mux, app)

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           utils.RequestLogger(logger, mux),
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("server started", "port", port)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error(utils.MessageServerFailed, "error", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error(utils.MessageServerShutdownFailed, "error", err)
			os.Exit(1)
		}
		logger.Info("server stopped")
	}
}
