package main

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
)

// paymentsProxy forwards payment requests to the Payments API.
func paymentsProxy() http.Handler {
	target := os.Getenv("PAYMENTS_API_URL")
	if target == "" {
		target = "http://localhost:5080"
	}

	upstream, err := url.Parse(target)
	if err != nil {
		panic(err)
	}

	return httputil.NewSingleHostReverseProxy(upstream)
}
