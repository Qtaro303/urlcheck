package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"time"
	"urlcheck/internal/httpcheck"
	"urlcheck/internal/input"
)

type Config struct {
	InputPath string
	Worker    int
	Timeout   time.Duration
	Contains  string
	JSONPath  string
}

func Run(cfg Config) error {
	// Валидация дефолтов
	if cfg.Worker <= 0 {
		cfg.Worker = 1
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 3 * time.Second
	}
	if cfg.InputPath == "" {
		cfg.InputPath = "urls.txt"
	}

	// Graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Читаем входные данные
	urls, err := input.ReadURLs(cfg.InputPath)
	if err != nil {
		return err
	}
	if len(urls) == 0 {
		fmt.Fprintln(os.Stderr, "no urls found")
		return nil
	}

	// Создаем один чекер и используем его во всех воркерах
	checker := httpcheck.NewChecker(cfg.Timeout, cfg.Contains)

}
