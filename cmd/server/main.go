package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/chojo5195/issue_house/internal/config"
	"github.com/chojo5195/issue_house/internal/server"
)

func main() {
	cfg := config.Load()
	var logger *slog.Logger
	if cfg.Env == "prod" {
		logger = slog.New(
			slog.NewJSONHandler(
				os.Stdout, &slog.HandlerOptions{
					Level: slog.LevelInfo,
				},
			),
		)
	} else {
		logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		}))
	}
	handler := server.NewHandler(logger)
	addr := ":" + cfg.Port
	logger.Info("starting server", "port", addr, "env", cfg.Env)

	if err := http.ListenAndServe(addr, handler); err != nil {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}
