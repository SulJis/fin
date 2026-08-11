package webui

import (
	"embed"
	"net/http"
)

//go:embed assets/* assets/fonts/*
var assets embed.FS

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /assets/app.css", asset("assets/app.css", "text/css; charset=utf-8"))
	mux.HandleFunc(
		"GET /assets/app.js",
		asset("assets/app.js", "text/javascript; charset=utf-8"),
	)
	mux.HandleFunc(
		"GET /assets/charts.js",
		asset("assets/charts.js", "text/javascript; charset=utf-8"),
	)
	mux.HandleFunc(
		"GET /assets/d3.v7.9.0.min.js",
		asset("assets/d3.v7.9.0.min.js", "text/javascript; charset=utf-8"),
	)
	mux.HandleFunc(
		"GET /assets/htmx.min.js",
		asset("assets/htmx.min.js", "text/javascript; charset=utf-8"),
	)
	for _, name := range []string{
		"IBMPlexSans-Regular.woff2", "IBMPlexSans-SemiBold.woff2", "IBMPlexSans-Bold.woff2",
		"IBMPlexMono-Regular.woff2", "IBMPlexMono-SemiBold.woff2", "IBMPlexMono-Bold.woff2",
	} {
		mux.HandleFunc("GET /assets/fonts/"+name, asset("assets/fonts/"+name, "font/woff2"))
	}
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
