package implementation

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"example.com/ticket-service/ticket"
)

type service struct {
	repository ticket.Repository
}

func NewService(repository ticket.Repository) ticket.Service {
	return &service{repository: repository}
}

func (s *service) Create(ctx context.Context, t ticket.Ticket) (string, error) {
	t.EventName = strings.TrimSpace(t.EventName)
	t.Seat = strings.TrimSpace(t.Seat)
	if t.EventName == "" || t.Seat == "" || t.Price < 0 {
		return "", ticket.ErrInvalidTicket
	}
	t.ID = uuid.New().String()
	t.Sold = false
	if err := s.repository.CreateTicket(ctx, t); err != nil {
		return "", err
	}
	return t.ID, nil
}

func (s *service) GetByID(ctx context.Context, id string) (ticket.Ticket, error) {
	return s.repository.GetTicketByID(ctx, id)
}

func (s *service) Sell(ctx context.Context, id string) error {
	return s.repository.SellTicket(ctx, id)
}
