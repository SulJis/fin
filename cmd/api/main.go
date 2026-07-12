// @title                       Fin API
// @version                     1.0
// @description                 Personal finance HTTP API.
// @host                        localhost:8080
// @BasePath                    /api/v1
package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/suljis/fin/docs"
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
	configureSwagger(cfg)

	settings := finhttp.Settings{
		Port:           cfg.HTTP.Port,
		ReadTimeout:    cfg.HTTP.ReadTimeout,
		WriteTimeout:   cfg.HTTP.WriteTimeout,
		MaxHeaderBytes: cfg.HTTP.MaxHeaderBytes,
	}
	dependencies, cleanup, err := bootstrap.BuildHTTPDependencies(ctx, cfg.Postgres)
	if err != nil {
		logger.Error("Failed to build HTTP dependencies", "error", err)
		os.Exit(1)
	}
	defer cleanup()
	err = finhttp.Run(ctx, settings, dependencies, logger, loggers.Access)
	if err != nil {
		logger.Error("Failed to run server", "error", err)
		os.Exit(1)
	}
}

func configureSwagger(cfg bootstrap.Config) {
	host := cfg.Swagger.Host
	if host == "" {
		host = fmt.Sprintf("localhost:%d", cfg.HTTP.Port)
	}

	schemes := make([]string, 0, 2)
	for _, scheme := range strings.Split(cfg.Swagger.Schemes, ",") {
		normalizedScheme := strings.TrimSpace(strings.ToLower(scheme))
		if normalizedScheme == "" {
			continue
		}
		schemes = append(schemes, normalizedScheme)
	}

	docs.SwaggerInfo.Host = host
	docs.SwaggerInfo.BasePath = cfg.Swagger.BasePath
	docs.SwaggerInfo.Schemes = schemes
}
