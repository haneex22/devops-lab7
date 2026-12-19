package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"

	"example.com/ticket-service/ticket"
	"example.com/ticket-service/transport"
)

var errInvalidJSON = errors.New("invalid JSON request body")

func NewHandler(endpoints transport.Endpoints) http.Handler {
	router := mux.NewRouter()
	options := []kithttp.ServerOption{
		kithttp.ServerErrorEncoder(encodeError),
	}
	router.Handle("/tickets", kithttp.NewServer(
		endpoints.Create,
		decodeCreateRequest,
		encodeResponse,
		options...,
	)).Methods(http.MethodPost)
	router.Handle("/tickets/{id}", kithttp.NewServer(
		endpoints.GetByID,
		decodeGetByIDRequest,
		encodeResponse,
		options...,
	)).Methods(http.MethodGet)
	router.Handle("/tickets/{id}/sell", kithttp.NewServer(
		endpoints.Sell,
		decodeSellRequest,
		encodeResponse,
		options...,
	)).Methods(http.MethodPatch)
	return router
}

func decodeCreateRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req transport.CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req.Ticket); err != nil {
		return nil, errInvalidJSON
	}
	return req, nil
}

func decodeGetByIDRequest(_ context.Context, r *http.Request) (interface{}, error) {
	return transport.GetByIDRequest{ID: mux.Vars(r)["id"]}, nil
}

func decodeSellRequest(_ context.Context, r *http.Request) (interface{}, error) {
	return transport.SellRequest{ID: mux.Vars(r)["id"]}, nil
}

func encodeResponse(_ context.Context, w http.ResponseWriter, response interface{}) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if _, ok := response.(transport.CreateResponse); ok {
		w.WriteHeader(http.StatusCreated)
	}
	return json.NewEncoder(w).Encode(response)
}

func encodeError(_ context.Context, err error, w http.ResponseWriter) {
	status := http.StatusInternalServerError
	message := "internal server error"
	switch {
	case errors.Is(err, errInvalidJSON),
		errors.Is(err, ticket.ErrInvalidTicket):
		status = http.StatusBadRequest
		message = err.Error()
	case errors.Is(err, ticket.ErrTicketNotFound):
		status = http.StatusNotFound
		message = err.Error()
	case errors.Is(err, ticket.ErrAlreadySold):
		status = http.StatusConflict
		message = err.Error()
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
