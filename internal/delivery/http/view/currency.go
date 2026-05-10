package view

import "github.com/suljis/fin/internal/query/readmodel"

type Currency struct {
	Name   string `json:"name" example:"US Dollar"`
	Symbol string `json:"symbol" example:"$"`
	Code   string `json:"code" example:"USD"`
}

type CurrencyList struct {
	Currencies []Currency `json:"currencies"`
	Total      int        `json:"total" example:"3"`
	Page       int        `json:"page" example:"1"`
	PageSize   int        `json:"page_size" example:"20"`
}

func CurrencyFromReadModel(currency readmodel.CurrencyView) Currency {
	return Currency{
		Name:   currency.Name,
		Symbol: currency.Symbol,
		Code:   currency.Code,
	}
}

func CurrencyListFromReadModel(currencyList readmodel.CurrencyList) CurrencyList {
	currencies := make([]Currency, len(currencyList.Currencies))
	for i, currency := range currencyList.Currencies {
		currencies[i] = CurrencyFromReadModel(currency)
	}

	return CurrencyList{
		Currencies: currencies,
		Total:      currencyList.Total,
		Page:       currencyList.Page,
		PageSize:   currencyList.PageSize,
	}
}
