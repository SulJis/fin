package bootstrap

import (
	"github.com/suljis/fin/internal/adapters/memory"
	appaccount "github.com/suljis/fin/internal/application/account"
	finhttp "github.com/suljis/fin/internal/delivery/http"
	queryaccount "github.com/suljis/fin/internal/query/account"
)

func BuildHTTPDependencies() *finhttp.Dependencies {
	store := memory.NewStore()
	txManager := memory.NewTransactionManager(store)

	accountRepo := memory.NewAccountRepository(store)
	accountCommandHandler := appaccount.NewCommandHandler(accountRepo, txManager)

	accountQueryRepo := memory.NewAccountQueryRepo(store)
	accountQueryHandler := queryaccount.NewQueryHandler(accountQueryRepo)

	return finhttp.NewDependencies(accountCommandHandler, accountQueryHandler)
}
