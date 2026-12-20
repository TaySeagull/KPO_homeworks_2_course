package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"vyshmarket/internal/payments/service"
)

type Handler struct{ service *service.Service }

// Creates a new handler
func New(service *service.Service) *Handler { return &Handler{service: service} }

// Registers the routes
func (handler *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /accounts", handler.create)
	mux.HandleFunc("POST /accounts/", handler.topup)
	mux.HandleFunc("GET /accounts/", handler.get)
	mux.HandleFunc("GET /health", func(writer http.ResponseWriter, request *http.Request) {
		write(writer, 200, map[string]string{"status": "ok"})
	})
}

// Create an account
func (handler *Handler) create(writer http.ResponseWriter, request *http.Request) {
	var query struct {
		UserID string `json:"user_id"`
	}

	if json.NewDecoder(request.Body).Decode(&query) != nil {
		write(writer, 400, map[string]string{"error": "invalid JSON"})
		return
	}

	acc, err := handler.service.CreateAccount(request.Context(), query.UserID)
	if err != nil {
		write(writer, 400, map[string]string{"error": err.Error()})
		return
	}
	write(writer, 201, acc)
}

// Update the amount
func (handler *Handler) topup(writer http.ResponseWriter, request *http.Request) {
	path := strings.Split(strings.Trim(request.URL.Path, "/"), "/")
	if len(path) != 3 || path[2] != "topups" {
		write(writer, 404, nil)
		return
	}

	var query struct {
		UserID string `json:"user_id"`
		Amount int64  `json:"amount"`
	}

	if json.NewDecoder(request.Body).Decode(&query) != nil {
		write(writer, 400, map[string]string{"error": "invalid JSON"})
		return
	}

	acc, err := handler.service.TopUp(request.Context(), path[1], query.UserID, query.Amount)
	if err != nil {
		write(writer, 400, map[string]string{"error": err.Error()})
		return
	}
	write(writer, 200, acc)
}

// Get the account
func (handler *Handler) get(writer http.ResponseWriter, request *http.Request) {
	id := strings.TrimPrefix(request.URL.Path, "/accounts/")
	acc, err := handler.service.Balance(request.Context(), id, request.URL.Query().Get("user_id"))
	if err != nil {
		write(writer, 404, map[string]string{"error": err.Error()})
		return
	}
	write(writer, 200, acc)
}

// Sends a JSON response with the specified status code
func write(writer http.ResponseWriter, code int, val any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(code)
	_ = json.NewEncoder(writer).Encode(val)
}
