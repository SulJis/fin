package readmodel

type CurrencyView struct {
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
	Code   string `json:"code"`
}

type CurrencyList struct {
	Currencies []CurrencyView `json:"currencies"`
	Total      int            `json:"total"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
}
