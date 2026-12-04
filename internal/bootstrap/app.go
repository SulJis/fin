package bootstrap

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/suljis/fin/internal/clock"
	finhttp "github.com/suljis/fin/internal/delivery/http"
	"github.com/suljis/fin/internal/id"
	accounts "github.com/suljis/fin/internal/modules/accounts"
	accountshttp "github.com/suljis/fin/internal/modules/accounts/http"
	accountspostgres "github.com/suljis/fin/internal/modules/accounts/postgres"
	accountsweb "github.com/suljis/fin/internal/modules/accounts/web"
	categories "github.com/suljis/fin/internal/modules/categories"
	categorieshttp "github.com/suljis/fin/internal/modules/categories/http"
	categoriespostgres "github.com/suljis/fin/internal/modules/categories/postgres"
	categoriesweb "github.com/suljis/fin/internal/modules/categories/web"
	currencies "github.com/suljis/fin/internal/modules/currencies"
	currencieshttp "github.com/suljis/fin/internal/modules/currencies/http"
	currenciespostgres "github.com/suljis/fin/internal/modules/currencies/postgres"
	currenciesweb "github.com/suljis/fin/internal/modules/currencies/web"
	identity "github.com/suljis/fin/internal/modules/identity"
	identitypostgres "github.com/suljis/fin/internal/modules/identity/postgres"
	identitysecurity "github.com/suljis/fin/internal/modules/identity/security"
	identityweb "github.com/suljis/fin/internal/modules/identity/web"
	investments "github.com/suljis/fin/internal/modules/investments"
	investmentspostgres "github.com/suljis/fin/internal/modules/investments/postgres"
	investmentstwelvedata "github.com/suljis/fin/internal/modules/investments/twelvedata"
	investmentsweb "github.com/suljis/fin/internal/modules/investments/web"
	overview "github.com/suljis/fin/internal/modules/overview"
	overviewweb "github.com/suljis/fin/internal/modules/overview/web"
	profile "github.com/suljis/fin/internal/modules/profile"
	profilepostgres "github.com/suljis/fin/internal/modules/profile/postgres"
	profileweb "github.com/suljis/fin/internal/modules/profile/web"
	"github.com/suljis/fin/internal/modules/projects"
	projectspostgres "github.com/suljis/fin/internal/modules/projects/postgres"
	projectsweb "github.com/suljis/fin/internal/modules/projects/web"
	transactions "github.com/suljis/fin/internal/modules/transactions"
	transactionshttp "github.com/suljis/fin/internal/modules/transactions/http"
	transactionspostgres "github.com/suljis/fin/internal/modules/transactions/postgres"
	transactionsweb "github.com/suljis/fin/internal/modules/transactions/web"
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
	accountCommands := accounts.NewCommands(accountRepository, txManager, ids, systemClock)
	accountQueries := accounts.NewQueries(accountRepository)
	currencyRepository := currenciespostgres.NewRepository(pool)
	currencyCommands := currencies.NewCommands(currencyRepository, txManager, ids, systemClock)
	currencyQueries := currencies.NewQueries(currencyRepository, currencyRepository)
	categoryRepository := categoriespostgres.NewRepository(pool)
	categoryCommands := categories.NewCommands(categoryRepository, txManager, ids, systemClock)
	categoryQueries := categories.NewQueries(categoryRepository)
	transactionRepository := transactionspostgres.NewRepository(pool)
	transactionCommands := transactions.NewCommands(
		transactionRepository,
		accountQueries,
		categoryQueries,
		txManager,
		ids,
		systemClock,
	)
	transactionQueries := transactions.NewQueries(transactionRepository)
	investmentRepository := investmentspostgres.NewRepository(pool)
	var quoteProvider investments.QuoteProvider
	if cfg.Investments.TwelveDataAPIKey != "" {
		quoteProvider = investmentstwelvedata.New(
			&http.Client{Timeout: cfg.Investments.QuoteTimeout},
			cfg.Investments.TwelveDataBaseURL,
			cfg.Investments.TwelveDataAPIKey,
		)
	}
	investmentCommands := investments.NewCommands(
		investmentRepository, accountQueries, quoteProvider, txManager, ids, systemClock,
	)
	investmentQueries := investments.NewQueries(investmentRepository, systemClock)
	overviewQueries := overview.NewQueries(accountQueries, transactionQueries, systemClock, investmentQueries)
	identityRepository := identitypostgres.NewRepository(pool)
	identityCommands := identity.NewCommands(
		identityRepository,
		txManager,
		identitysecurity.BcryptHasher{},
		identitysecurity.RandomTokenGenerator{},
		cfg.Identity.SessionTTL,
		ids,
		systemClock,
	)
	identityQueries := identity.NewQueries(identityRepository, systemClock)
	identityHandler := identityweb.NewHandler(
		identityCommands,
		identityQueries,
		cfg.Identity.SessionTTL,
		cfg.Env == "production",
		systemClock,
	)
	profileRepository := profilepostgres.NewRepository(pool)
	profileCommands := profile.NewCommands(profileRepository)
	profileQueries := profile.NewQueries(profileRepository)
	projectRepository := projectspostgres.NewRepository(pool)
	projectCommands := projects.NewCommands(projectRepository, currencyQueries, ids, systemClock)
	projectQueries := projects.NewQueries(projectRepository)
	dependencies := finhttp.NewDependencies(
		identityHandler,
		overviewweb.NewHandler(overviewQueries),
		profileweb.NewHandler(profileCommands, profileQueries, identityCommands),
		projectsweb.NewHandler(projectCommands, projectQueries, currencyQueries),
		accountshttp.NewHandler(accountCommands, accountQueries),
		accountsweb.NewHandler(accountCommands, accountQueries, transactionQueries, currencyQueries),
		investmentsweb.NewHandler(
			investmentCommands, investmentQueries, accountQueries, currencyQueries,
			quoteProvider != nil,
		),
		currencieshttp.NewHandler(currencyCommands, currencyQueries),
		currenciesweb.NewHandler(currencyCommands, currencyQueries),
		categorieshttp.NewHandler(categoryCommands, categoryQueries),
		categoriesweb.NewHandler(categoryCommands, categoryQueries),
		transactionshttp.NewHandler(transactionCommands, transactionQueries),
		transactionsweb.NewHandler(
			transactionCommands, transactionQueries, accountQueries, categoryQueries,
		),
	)
	dependencies.Use(identityHandler.AuthenticationMiddleware)
	return dependencies, pool.Close, nil
}
