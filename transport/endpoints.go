package transport

import (
	"context"

	"github.com/go-kit/kit/endpoint"

	"example.com/ticket-service/ticket"
)

type CreateRequest struct {
	Ticket ticket.Ticket
}

type CreateResponse struct {
	ID string `json:"id"`
}

type GetByIDRequest struct {
	ID string
}

type GetByIDResponse struct {
	Ticket ticket.Ticket `json:"ticket"`
}

type SellRequest struct {
	ID string
}

type SellResponse struct{}

type Endpoints struct {
	Create  endpoint.Endpoint
	GetByID endpoint.Endpoint
	Sell    endpoint.Endpoint
}

func MakeEndpoints(s ticket.Service) Endpoints {
	return Endpoints{
		Create:  makeCreateEndpoint(s),
		GetByID: makeGetByIDEndpoint(s),
		Sell:    makeSellEndpoint(s),
	}
}

func makeCreateEndpoint(s ticket.Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(CreateRequest)
		id, err := s.Create(ctx, req.Ticket)
		if err != nil {
			return nil, err
		}
		return CreateResponse{ID: id}, nil
	}
}

func makeGetByIDEndpoint(s ticket.Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(GetByIDRequest)
		t, err := s.GetByID(ctx, req.ID)
		if err != nil {
			return nil, err
		}
		return GetByIDResponse{Ticket: t}, nil
	}
}

func makeSellEndpoint(s ticket.Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(SellRequest)
		if err := s.Sell(ctx, req.ID); err != nil {
			return nil, err
		}
		return SellResponse{}, nil
	}
}
