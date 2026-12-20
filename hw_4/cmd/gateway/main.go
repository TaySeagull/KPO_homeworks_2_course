package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"time"
)

// Envoke gateway
func env(key, def string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return def
}

// Proxyr edirectы HTTP requests to another server
func proxy(target string) http.Handler {
	url, err := url.Parse(target)
	if err != nil {
		log.Fatal(err)
	}

	return httputil.NewSingleHostReverseProxy(url)
}

// main func
func main() {
	mux := http.NewServeMux()

	orders := proxy(env("ORDERS_URL", "http://orders:8081"))
	payments := proxy(env("PAYMENTS_URL", "http://payments:8082"))

	mux.Handle("/api/orders", http.StripPrefix("/api", orders))
	mux.Handle("/api/orders/", http.StripPrefix("/api", orders))
	mux.Handle("/api/accounts", http.StripPrefix("/api", payments))
	mux.Handle("/api/accounts/", http.StripPrefix("/api", payments))
	mux.HandleFunc("GET /health", func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(200)
		_, _ = writer.Write([]byte(`{"status":"ok"}`))
	})

	server := &http.Server{Addr: ":" + env("GATEWAY_PORT", "8080"), Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
