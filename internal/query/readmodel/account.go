package readmodel

import "github.com/google/uuid"

type AccountView struct {
	UUID     uuid.UUID    `json:"uuid"`
	Name     string       `json:"name"`
	Currency CurrencyView `json:"currency"`
}

type AccountList struct {
	Accounts []AccountView `json:"accounts"`
	Total    int           `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"page_size"`
}
