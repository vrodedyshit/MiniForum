package logger

import (
	"log/slog"
	"os"

	"1337bo4rd/internal/adapter/config"
)

var logger *slog.Logger

func Set(config *config.App) {
	logger = slog.New(
		slog.NewTextHandler(os.Stderr, nil),
	)

	slog.SetDefault(logger)
}
