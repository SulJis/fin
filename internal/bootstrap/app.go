package bootstrap

import (
	"github.com/suljis/fin/internal/adapters/memory"
	appaccount "github.com/suljis/fin/internal/application/account"
	queryaccount "github.com/suljis/fin/internal/query/account"
	querycurrency "github.com/suljis/fin/internal/query/currency"
)

type AppDependencies struct {
	accountCommandHandler *appaccount.CommandHandler
	accountQueryHandler   *queryaccount.QueryHandler
	currencyQueryHandler  *querycurrency.QueryHandler
}

func BuildAppDependencies() (*AppDependencies, error) {
	store, err := memory.NewStore()
	if err != nil {
		return nil, err
	}
	txManager := memory.NewTransactionManager(store)

	accountRepo := memory.NewAccountRepository(store)
	currencyRepo := memory.NewCurrencyRepository(store)
	accountCommandHandler := appaccount.NewCommandHandler(accountRepo, currencyRepo, txManager)

	accountQueryRepo := memory.NewAccountQueryRepo(store)
	accountQueryHandler := queryaccount.NewQueryHandler(accountQueryRepo)

	currencyQueryRepo := memory.NewCurrenciesQueryRepo(store)
	currencyQueryHandler := querycurrency.NewQueryHandler(currencyQueryRepo)

	return &AppDependencies{
		accountCommandHandler: accountCommandHandler,
		accountQueryHandler:   accountQueryHandler,
		currencyQueryHandler:  currencyQueryHandler,
	}, nil
}

func (d *AppDependencies) AccountCommandHandler() *appaccount.CommandHandler {
	return d.accountCommandHandler
}

func (d *AppDependencies) AccountQueryHandler() *queryaccount.QueryHandler {
	return d.accountQueryHandler
}

func (d *AppDependencies) CurrencyQueryHandler() *querycurrency.QueryHandler {
	return d.currencyQueryHandler
}
