package app

import (
	"log/slog"
	"os"
	"time"
)

type App struct{}

func New() *App {
	return &App{}
}

func (a *App) Run() int {
	// _, _ := context.WithCancel(context.Background())

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	logger.Info("starting app")
	time.Sleep(100)
	logger.Info("ending app")
	return 0
}
