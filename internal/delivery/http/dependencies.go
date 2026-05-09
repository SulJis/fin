package http

import (
	app_account "github.com/suljis/fin/internal/application/account"
	query_account "github.com/suljis/fin/internal/query/account"
)

type Dependencies struct {
	accountCommandHandler *app_account.CommandHandler
	accountQueryHandler   *query_account.QueryHandler
}

func NewDependencies(accountCommandHandler *app_account.CommandHandler, accountQueryHandler *query_account.QueryHandler) *Dependencies {
	return &Dependencies{
		accountCommandHandler: accountCommandHandler,
		accountQueryHandler:   accountQueryHandler,
	}
}

func (d *Dependencies) AccountCommandHandler() *app_account.CommandHandler {
	return d.accountCommandHandler
}

func (d *Dependencies) AccountQueryHandler() *query_account.QueryHandler {
	return d.accountQueryHandler
}
