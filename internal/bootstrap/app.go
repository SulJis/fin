package bootstrap

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/suljis/fin/internal/clock"
	finhttp "github.com/suljis/fin/internal/delivery/http"
	"github.com/suljis/fin/internal/id"
	accountshttp "github.com/suljis/fin/internal/modules/accounts/adapters/http"
	accountspostgres "github.com/suljis/fin/internal/modules/accounts/adapters/postgres"
	accountsweb "github.com/suljis/fin/internal/modules/accounts/adapters/web"
	accountcommands "github.com/suljis/fin/internal/modules/accounts/commands"
	accountqueries "github.com/suljis/fin/internal/modules/accounts/queries"
	categorieshttp "github.com/suljis/fin/internal/modules/categories/adapters/http"
	categoriespostgres "github.com/suljis/fin/internal/modules/categories/adapters/postgres"
	categoriesweb "github.com/suljis/fin/internal/modules/categories/adapters/web"
	categorycommands "github.com/suljis/fin/internal/modules/categories/commands"
	categoryqueries "github.com/suljis/fin/internal/modules/categories/queries"
	currencieshttp "github.com/suljis/fin/internal/modules/currencies/adapters/http"
	currenciespostgres "github.com/suljis/fin/internal/modules/currencies/adapters/postgres"
	currenciesweb "github.com/suljis/fin/internal/modules/currencies/adapters/web"
	currencycommands "github.com/suljis/fin/internal/modules/currencies/commands"
	currencyqueries "github.com/suljis/fin/internal/modules/currencies/queries"
	identitypostgres "github.com/suljis/fin/internal/modules/identity/adapters/postgres"
	identitysecurity "github.com/suljis/fin/internal/modules/identity/adapters/security"
	identityweb "github.com/suljis/fin/internal/modules/identity/adapters/web"
	identitycommands "github.com/suljis/fin/internal/modules/identity/commands"
	identityqueries "github.com/suljis/fin/internal/modules/identity/queries"
	overviewweb "github.com/suljis/fin/internal/modules/overview/adapters/web"
	overviewqueries "github.com/suljis/fin/internal/modules/overview/queries"
	profilepostgres "github.com/suljis/fin/internal/modules/profile/adapters/postgres"
	profileweb "github.com/suljis/fin/internal/modules/profile/adapters/web"
	profilecommands "github.com/suljis/fin/internal/modules/profile/commands"
	profilequeries "github.com/suljis/fin/internal/modules/profile/queries"
	transactionshttp "github.com/suljis/fin/internal/modules/transactions/adapters/http"
	transactionspostgres "github.com/suljis/fin/internal/modules/transactions/adapters/postgres"
	transactionsweb "github.com/suljis/fin/internal/modules/transactions/adapters/web"
	transactioncommands "github.com/suljis/fin/internal/modules/transactions/commands"
	transactionqueries "github.com/suljis/fin/internal/modules/transactions/queries"
	transactionpostgres "github.com/suljis/fin/internal/transaction/postgres"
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
	txManager := transactionpostgres.NewManager(pool)
	ids := id.GeneratorFunc(id.New)
	systemClock := clock.SourceFunc(clock.Now)
	accountRepository := accountspostgres.NewRepository(pool)
	accountCommands := accountcommands.NewService(accountRepository, txManager, ids, systemClock)
	accountQueries := accountqueries.NewService(accountRepository)
	currencyRepository := currenciespostgres.NewRepository(pool)
	currencyCommands := currencycommands.NewService(currencyRepository, txManager, ids, systemClock)
	currencyQueries := currencyqueries.NewService(currencyRepository, currencyRepository)
	categoryRepository := categoriespostgres.NewRepository(pool)
	categoryCommands := categorycommands.NewService(categoryRepository, txManager, ids, systemClock)
	categoryQueries := categoryqueries.NewService(categoryRepository)
	transactionRepository := transactionspostgres.NewRepository(pool)
	transactionCommands := transactioncommands.NewService(
		transactionRepository,
		accountQueries,
		categoryQueries,
		txManager,
		ids,
		systemClock,
	)
	transactionQueries := transactionqueries.NewService(transactionRepository)
	overviewQueries := overviewqueries.NewService(accountQueries, transactionQueries, systemClock)
	identityRepository := identitypostgres.NewRepository(pool)
	identityCommands := identitycommands.NewService(
		identityRepository,
		txManager,
		identitysecurity.BcryptHasher{},
		identitysecurity.RandomTokenGenerator{},
		cfg.Identity.SessionTTL,
		ids,
		systemClock,
	)
	identityQueries := identityqueries.NewService(identityRepository, systemClock)
	identityHandler := identityweb.NewHandler(
		identityCommands,
		identityQueries,
		cfg.Identity.SessionTTL,
		cfg.Env == "production",
		systemClock,
	)
	profileRepository := profilepostgres.NewRepository(pool)
	profileCommands := profilecommands.NewService(profileRepository)
	profileQueries := profilequeries.NewService(profileRepository)
	dependencies := finhttp.NewDependencies(
		identityHandler,
		overviewweb.NewHandler(overviewQueries),
		profileweb.NewHandler(profileCommands, profileQueries, identityCommands),
		accountshttp.NewHandler(accountCommands, accountQueries),
		accountsweb.NewHandler(accountCommands, accountQueries, transactionQueries, currencyQueries),
		currencieshttp.NewHandler(currencyCommands, currencyQueries),
		currenciesweb.NewHandler(currencyCommands, currencyQueries),
		categorieshttp.NewHandler(categoryCommands, categoryQueries),
		categoriesweb.NewHandler(categoryCommands, categoryQueries),
		transactionshttp.NewHandler(transactionCommands, transactionQueries),
		transactionsweb.NewHandler(transactionCommands, transactionQueries, accountQueries, categoryQueries),
	)
	dependencies.Use(identityHandler.AuthenticationMiddleware)
	return dependencies, pool.Close, nil
}
