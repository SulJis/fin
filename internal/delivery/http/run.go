package http

import (
	"context"
	"os"
	"os/signal"
	"sync"

	"github.com/suljis/fin/pkg/logging"
)

func Run(
	ctx context.Context,
	settings Settings,
	dependencies *Dependencies,
	logger logging.Logger,
	accessLogger logging.Logger,
) error {
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()

	logger.Info("App is starting")

	httpServer := NewServer(settings, dependencies, logger, accessLogger)
	go httpServer.listenAndServe()

	var wg sync.WaitGroup
	wg.Add(1)
	go httpServer.shutdown(ctx, &wg)
	wg.Wait()

	return nil
}
