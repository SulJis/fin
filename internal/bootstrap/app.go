package bootstrap

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	finhttp "github.com/suljis/fin/internal/delivery/http"
	"github.com/suljis/fin/internal/ledger/accounts"
	accountshttp "github.com/suljis/fin/internal/ledger/accounts/http"
	accountspostgres "github.com/suljis/fin/internal/ledger/accounts/postgres"
	"github.com/suljis/fin/internal/ledger/currencies"
	currencieshttp "github.com/suljis/fin/internal/ledger/currencies/http"
	currenciespostgres "github.com/suljis/fin/internal/ledger/currencies/postgres"
)

func BuildHTTPDependencies(
	ctx context.Context,
	cfg PostgresConfig,
) (*finhttp.Dependencies, func(), error) {
	poolConfig, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, nil, fmt.Errorf("parse postgres config: %w", err)
	}
	poolConfig.MaxConns = cfg.MaxConns
	poolConfig.MinConns = cfg.MinConns
	poolConfig.MaxConnIdleTime = cfg.MaxConnIdleTime
	poolConfig.MaxConnLifetime = cfg.MaxConnLifetime
	connectCtx, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(connectCtx, poolConfig)
	if err != nil {
		return nil, nil, fmt.Errorf("connect postgres: %w", err)
	}
	if err = pool.Ping(connectCtx); err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("ping postgres: %w", err)
	}
	accountRepository := accountspostgres.NewRepository(pool)
	accountCommands := accounts.NewCommandService(accountRepository)
	accountQueries := accounts.NewQueryService(accountRepository)
	currencyQueries := currencies.NewQueryService(currenciespostgres.NewRepository(pool))
	return finhttp.NewDependencies(
		accountshttp.NewHandler(accountCommands, accountQueries),
		currencieshttp.NewHandler(currencyQueries),
	), pool.Close, nil
}
