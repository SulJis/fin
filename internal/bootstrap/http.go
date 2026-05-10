package bootstrap

import (
	finhttp "github.com/suljis/fin/internal/delivery/http"
)

func BuildHTTPDependencies() (*finhttp.Dependencies, error) {
	appDependencies, err := BuildAppDependencies()
	if err != nil {
		return nil, err
	}
	return finhttp.NewDependencies(
		appDependencies.AccountCommandHandler(),
		appDependencies.AccountQueryHandler(),
		appDependencies.CurrencyQueryHandler(),
	), nil
}
