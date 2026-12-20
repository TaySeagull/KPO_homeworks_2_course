package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"vyshmarket/internal/orders/domain"
	"vyshmarket/internal/orders/service"
)

type Handler struct{ service *service.Service }

// Creates handler
func New(service *service.Service) *Handler { return &Handler{service: service} }

// Register the routes
func (handler *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /orders", handler.create)
	mux.HandleFunc("GET /orders", handler.list)
	mux.HandleFunc("GET /orders/", handler.get)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { write(w, 200, map[string]string{"status": "ok"}) })
}

// Create the order
func (handler *Handler) create(writer http.ResponseWriter, request *http.Request) {
	var query struct {
		UserID    string `json:"user_id"`
		AccountID string `json:"account_id"`
		Amount    int64  `json:"amount"`
	}

	if json.NewDecoder(request.Body).Decode(&query) != nil {
		write(writer, 400, map[string]string{"error": "invalid JSON"})
		return
	}

	order, err := handler.service.Create(request.Context(), query.UserID, query.AccountID, query.Amount)
	if err != nil {
		write(writer, 400, map[string]string{"error": err.Error()})
		return
	}
	write(writer, 202, order)
}

// Get the list of orders
func (handler *Handler) list(writer http.ResponseWriter, request *http.Request) {
	user := request.URL.Query().Get("user_id")
	if user == "" {
		write(writer, 400, map[string]string{"error": "user_id is required"})
		return
	}

	value, err := handler.service.List(request.Context(), user)
	if err != nil {
		write(writer, 500, map[string]string{"error": "internal error"})
		return
	}

	write(writer, 200, value)
}

// Get the specific order
func (handler *Handler) get(writer http.ResponseWriter, request *http.Request) {
	id := strings.TrimPrefix(request.URL.Path, "/orders/")
	order, err := handler.service.Get(request.Context(), id, request.URL.Query().Get("user_id"))
	if err != nil {
		code := 404
		if err != domain.ErrNotFound {
			code = 500
		}
		write(writer, code, map[string]string{"error": err.Error()})
		return
	}

	write(writer, 200, order)
}

// Sends a JSON response with the specified status code
func write(writer http.ResponseWriter, code int, val any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(code)
	_ = json.NewEncoder(writer).Encode(val)
}

var _ = strconv.Itoa
var _ context.Context
