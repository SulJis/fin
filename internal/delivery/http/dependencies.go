package http

import (
	appAccount "github.com/suljis/fin/internal/application/account"
	queryAccount "github.com/suljis/fin/internal/query/account"
	queryCurrency "github.com/suljis/fin/internal/query/currency"
)

type Dependencies struct {
	accountCommandHandler *appAccount.CommandHandler
	accountQueryHandler   *queryAccount.QueryHandler

	currencyQueryHandler *queryCurrency.QueryHandler
}

func NewDependencies(
	accountCommandHandler *appAccount.CommandHandler,
	accountQueryHandler *queryAccount.QueryHandler,
	currencyQueryHandler *queryCurrency.QueryHandler,
) *Dependencies {
	return &Dependencies{
		accountCommandHandler: accountCommandHandler,
		accountQueryHandler:   accountQueryHandler,
		currencyQueryHandler:  currencyQueryHandler,
	}
}

func (d *Dependencies) AccountCommandHandler() *appAccount.CommandHandler {
	return d.accountCommandHandler
}

func (d *Dependencies) AccountQueryHandler() *queryAccount.QueryHandler {
	return d.accountQueryHandler
}

func (d *Dependencies) CurrencyQueryHandler() *queryCurrency.QueryHandler {
	return d.currencyQueryHandler
}
