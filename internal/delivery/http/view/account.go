package view

import (
	"github.com/google/uuid"
	"github.com/suljis/fin/internal/query/readmodel"
)

type Account struct {
	UUID     uuid.UUID `json:"uuid"     example:"550e8400-e29b-41d4-a716-446655440000"`
	Name     string    `json:"name"     example:"Cash wallet"`
	Currency Currency  `json:"currency"`
}

type AccountList struct {
	Accounts []Account `json:"accounts"`
	Total    int       `json:"total"     example:"1"`
	Page     int       `json:"page"      example:"1"`
	PageSize int       `json:"page_size" example:"20"`
}

func AccountFromReadModel(account *readmodel.AccountView) Account {
	if account == nil {
		return Account{}
	}

	return Account{
		UUID:     account.UUID,
		Name:     account.Name,
		Currency: CurrencyFromReadModel(account.Currency),
	}
}

func AccountListFromReadModel(accountList readmodel.AccountList) AccountList {
	accounts := make([]Account, len(accountList.Accounts))
	for i, account := range accountList.Accounts {
		accounts[i] = AccountFromReadModel(&account)
	}

	return AccountList{
		Accounts: accounts,
		Total:    accountList.Total,
		Page:     accountList.Page,
		PageSize: accountList.PageSize,
	}
}
