package bootstrap

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	finhttp "github.com/suljis/fin/internal/delivery/http"
	"github.com/suljis/fin/internal/identity"
	identitypostgres "github.com/suljis/fin/internal/identity/postgres"
	identityweb "github.com/suljis/fin/internal/identity/web"
	"github.com/suljis/fin/internal/ledger/accounts"
	accountshttp "github.com/suljis/fin/internal/ledger/accounts/http"
	accountspostgres "github.com/suljis/fin/internal/ledger/accounts/postgres"
	accountsweb "github.com/suljis/fin/internal/ledger/accounts/web"
	"github.com/suljis/fin/internal/ledger/categories"
	categorieshttp "github.com/suljis/fin/internal/ledger/categories/http"
	categoriespostgres "github.com/suljis/fin/internal/ledger/categories/postgres"
	categoriesweb "github.com/suljis/fin/internal/ledger/categories/web"
	"github.com/suljis/fin/internal/ledger/currencies"
	currencieshttp "github.com/suljis/fin/internal/ledger/currencies/http"
	currenciespostgres "github.com/suljis/fin/internal/ledger/currencies/postgres"
	currenciesweb "github.com/suljis/fin/internal/ledger/currencies/web"
	"github.com/suljis/fin/internal/ledger/transactions"
	transactionshttp "github.com/suljis/fin/internal/ledger/transactions/http"
	transactionspostgres "github.com/suljis/fin/internal/ledger/transactions/postgres"
	transactionsweb "github.com/suljis/fin/internal/ledger/transactions/web"
	"github.com/suljis/fin/internal/profile"
	profilepostgres "github.com/suljis/fin/internal/profile/postgres"
	profileweb "github.com/suljis/fin/internal/profile/web"
)

func BuildHTTPDependencies(
	ctx context.Context,
	cfg Config,
) (*finhttp.Dependencies, func(), error) {
	poolConfig, err := pgxpool.ParseConfig(cfg.Postgres.DSN())
	if err != nil {
		return nil, nil, fmt.Errorf("parse postgres config: %w", err)
	}
	poolConfig.MaxConns = cfg.Postgres.MaxConns
	poolConfig.MinConns = cfg.Postgres.MinConns
	poolConfig.MaxConnIdleTime = cfg.Postgres.MaxConnIdleTime
	poolConfig.MaxConnLifetime = cfg.Postgres.MaxConnLifetime
	connectCtx, cancel := context.WithTimeout(ctx, cfg.Postgres.ConnectTimeout)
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
	currencyRepository := currenciespostgres.NewRepository(pool)
	currencyCommands := currencies.NewService(currencyRepository)
	currencyQueries := currencies.NewQueryService(currencyRepository)
	categoryService := categories.NewService(categoriespostgres.NewRepository(pool))
	transactionService := transactions.NewService(transactionspostgres.NewRepository(pool))
	identityRepository := identitypostgres.NewRepository(pool)
	identityService := identity.NewService(
		identityRepository,
		identitypostgres.NewTxManager(pool),
		identity.BcryptHasher{},
		identity.RandomTokenGenerator{},
		cfg.Identity.SessionTTL,
	)
	identityHandler := identityweb.NewHandler(
		identityService,
		cfg.Identity.SessionTTL,
		cfg.Env == "production",
	)
	profileService := profile.NewService(profilepostgres.NewRepository(pool))
	dependencies := finhttp.NewDependencies(
		identityHandler,
		profileweb.NewHandler(profileService),
		accountshttp.NewHandler(accountCommands, accountQueries),
		accountsweb.NewHandler(accountCommands, accountQueries, currencyQueries),
		currencieshttp.NewHandler(currencyCommands, currencyQueries),
		currenciesweb.NewHandler(currencyCommands, currencyQueries),
		categorieshttp.NewHandler(categoryService),
		categoriesweb.NewHandler(categoryService),
		transactionshttp.NewHandler(transactionService),
		transactionsweb.NewHandler(transactionService, accountQueries, categoryService),
	)
	dependencies.Use(identityHandler.AuthenticationMiddleware)
	return dependencies, pool.Close, nil
}
