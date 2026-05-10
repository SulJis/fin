package bootstrap

import (
	"github.com/suljis/fin/internal/adapters/memory"
	appaccount "github.com/suljis/fin/internal/application/account"
	finhttp "github.com/suljis/fin/internal/delivery/http"
	queryaccount "github.com/suljis/fin/internal/query/account"
	querycurrency "github.com/suljis/fin/internal/query/currency"
)

func BuildHTTPDependencies() (*finhttp.Dependencies, error) {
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

	return finhttp.NewDependencies(
		accountCommandHandler,
		accountQueryHandler,
		currencyQueryHandler,
	), nil
}
