package main

import (
	"flag"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWebUIEnabledByDefault(t *testing.T) {
	if f := flag.Lookup("http.disableWebUI"); f == nil || f.DefValue != "false" {
		t.Fatal("-http.disableWebUI must default to false")
	}
}

func TestWebUIRoutes(t *testing.T) {
	check := func(path, accept string, want bool) {
		t.Helper()
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r.Header.Set("Accept", accept)
		if got := isWebUIRequest(r); got != want {
			t.Errorf("%s (Accept %q): got isWebUIRequest=%t, want %t", path, accept, got, want)
		}
	}

	for _, path := range []string{
		"/", "/vmui", "/vmui/", "/vmui/index.html", "/graph", "/graph/",
		"/prometheus/vmui/", "/graphite/graph/", "/prometheus//graph/assets/app.js",
		"/targets", "/prometheus/targets", "/service-discovery", "/prometheus/service-discovery",
		"/static/", "/prometheus/static/css/bootstrap.min.css", "/expand-with-exprs",
		"/prometheus/metric-relabel-debug", "/target-relabel-debug", "/vmalert", "/vmalert/groups",
		"/vmalert/", "/vmalert/alerts", "/vmalert/alert", "/vmalert/rule", "/vmalert/notifiers", "/vmalert/static/",
		"/debug/pprof/", "/favicon.ico", "/vmui/favicon.ico",
	} {
		check(path, "text/html", true)
	}
	check("/targets", "*/*", false)
	for _, path := range []string{
		"/api/v1/targets", "/prometheus/api/v1/targets", "/api/v1/rules", "/rules",
		"/expand-with-exprs?format=json", "/prettify-query?query=up",
		"/metric-relabel-debug?format=json", "/target-relabel-debug?format=json",
		"/vmui/config.json", "/graph/timezone", "/vmui/custom-dashboards",
		"/debug/pprof/goroutine", "/health", "/api/v1/query", "/api/v1/write", "/vmalert/api/v1/rules",
		"/vmalert/api/v1/alerts", "/vmalert/metrics", "/vmalert/health",
	} {
		check(path, "text/html", false)
	}
	r := httptest.NewRequest(http.MethodPost, "/expand-with-exprs", strings.NewReader("format=json"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if isWebUIRequest(r) {
		t.Fatal("POST requesting JSON must retain authentication")
	}
}
