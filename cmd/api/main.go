// @title                       Fin API
// @version                     1.0
// @description                 Personal finance HTTP API.
// @host                        localhost:8080
// @BasePath                    /v1
package main

import (
	"context"
	"fmt"
	"os"

	_ "github.com/suljis/fin/docs" // generated Swagger/OpenAPI doc (swag init)
	"github.com/suljis/fin/internal/bootstrap"
	finhttp "github.com/suljis/fin/internal/delivery/http"
)

func main() {
	ctx := context.Background()
	cfg, err := bootstrap.LoadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}

	loggers, err := bootstrap.SetupLoggers(cfg.Logging)
	if err != nil {
		fmt.Fprintf(os.Stderr, "setup loggers: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		if closeErr := loggers.Close(); closeErr != nil {
			fmt.Fprintf(os.Stderr, "close loggers: %v\n", closeErr)
		}
	}()

	logger := loggers.App
	settings := finhttp.Settings{
		Port:           cfg.HTTP.Port,
		ReadTimeout:    cfg.HTTP.ReadTimeout,
		WriteTimeout:   cfg.HTTP.WriteTimeout,
		MaxHeaderBytes: cfg.HTTP.MaxHeaderBytes,
	}
	dependencies, err := bootstrap.BuildHTTPDependencies()
	if err != nil {
		logger.Error("Failed to build HTTP dependencies", "error", err)
		os.Exit(1)
	}
	err = finhttp.Run(ctx, settings, dependencies, logger, loggers.Access)
	if err != nil {
		logger.Error("Failed to run server", "error", err)
		os.Exit(1)
	}
}
