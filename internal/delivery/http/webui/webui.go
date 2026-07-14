package webui

import (
	"embed"
	"net/http"
)

type Navigation string

const (
	NavigationNone         Navigation = ""
	NavigationOverview     Navigation = "overview"
	NavigationAccounts     Navigation = "accounts"
	NavigationTransactions Navigation = "transactions"
	NavigationCategories   Navigation = "categories"
	NavigationCurrencies   Navigation = "currencies"
	NavigationProfile      Navigation = "profile"
)

//go:embed assets/*
var assets embed.FS

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /assets/app.css", asset("assets/app.css", "text/css; charset=utf-8"))
	mux.HandleFunc(
		"GET /assets/app.js",
		asset("assets/app.js", "text/javascript; charset=utf-8"),
	)
	mux.HandleFunc(
		"GET /assets/htmx.min.js",
		asset("assets/htmx.min.js", "text/javascript; charset=utf-8"),
	)
}

func asset(name, contentType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		content, err := assets.ReadFile(name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = w.Write(content)
	}
}
