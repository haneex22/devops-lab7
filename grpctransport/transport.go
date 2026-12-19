package grpctransport

import (
	"context"
	"errors"

	kitgrpc "github.com/go-kit/kit/transport/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	ticketv1 "example.com/ticket-service/api/ticket/v1"
	"example.com/ticket-service/ticket"
	"example.com/ticket-service/transport"
)

type server struct {
	ticketv1.UnimplementedTicketServiceServer
	create  kitgrpc.Handler
	getByID kitgrpc.Handler
	sell    kitgrpc.Handler
}

func NewServer(endpoints transport.Endpoints) ticketv1.TicketServiceServer {
	return &server{
		create: kitgrpc.NewServer(
			endpoints.Create,
			decodeCreateRequest,
			encodeCreateResponse,
		),
		getByID: kitgrpc.NewServer(
			endpoints.GetByID,
			decodeGetByIDRequest,
			encodeGetByIDResponse,
		),
		sell: kitgrpc.NewServer(
			endpoints.Sell,
			decodeSellRequest,
			encodeSellResponse,
		),
	}
}

func (s *server) Create(
	ctx context.Context,
	req *ticketv1.CreateTicketRequest,
) (*ticketv1.CreateTicketResponse, error) {
	_, response, err := s.create.ServeGRPC(ctx, req)
	if err != nil {
		return nil, encodeError(err)
	}
	return response.(*ticketv1.CreateTicketResponse), nil
}

func (s *server) GetByID(
	ctx context.Context,
	req *ticketv1.GetTicketByIDRequest,
) (*ticketv1.GetTicketByIDResponse, error) {
	_, response, err := s.getByID.ServeGRPC(ctx, req)
	if err != nil {
		return nil, encodeError(err)
	}
	return response.(*ticketv1.GetTicketByIDResponse), nil
}

func (s *server) Sell(
	ctx context.Context,
	req *ticketv1.SellRequest,
) (*ticketv1.SellResponse, error) {
	_, response, err := s.sell.ServeGRPC(ctx, req)
	if err != nil {
		return nil, encodeError(err)
	}
	return response.(*ticketv1.SellResponse), nil
}

func decodeCreateRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(*ticketv1.CreateTicketRequest)
	return transport.CreateRequest{
		Ticket: ticket.Ticket{
			EventName: req.GetEventName(),
			Seat:      req.GetSeat(),
			Price:     req.GetPrice(),
		},
	}, nil
}

func decodeGetByIDRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(*ticketv1.GetTicketByIDRequest)
	return transport.GetByIDRequest{ID: req.GetId()}, nil
}

func decodeSellRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(*ticketv1.SellRequest)
	return transport.SellRequest{ID: req.GetId()}, nil
}

func encodeCreateResponse(_ context.Context, response interface{}) (interface{}, error) {
	result := response.(transport.CreateResponse)
	return &ticketv1.CreateTicketResponse{Id: result.ID}, nil
}

func encodeGetByIDResponse(_ context.Context, response interface{}) (interface{}, error) {
	t := response.(transport.GetByIDResponse).Ticket
	return &ticketv1.GetTicketByIDResponse{
		Ticket: &ticketv1.Ticket{
			Id:        t.ID,
			EventName: t.EventName,
			Seat:      t.Seat,
			Price:     t.Price,
			Sold:      t.Sold,
		},
	}, nil
}

func encodeSellResponse(_ context.Context, _ interface{}) (interface{}, error) {
	return &ticketv1.SellResponse{}, nil
}

func encodeError(err error) error {
	if _, ok := status.FromError(err); ok {
		return err
	}
	switch {
	case errors.Is(err, ticket.ErrTicketNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, ticket.ErrInvalidTicket):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, ticket.ErrAlreadySold):
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		return status.Error(codes.Internal, "internal server error")
	}
}
