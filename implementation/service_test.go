package implementation_test

import (
	"context"
	"errors"
	"testing"

	"example.com/ticket-service/implementation"
	"example.com/ticket-service/repository"
	"example.com/ticket-service/ticket"
)

func newService() ticket.Service {
	return implementation.NewService(repository.NewMemoryRepository())
}

func TestCreateAndGetTicket(t *testing.T) {
	ctx := context.Background()
	svc := newService()

	id, err := svc.Create(ctx, ticket.Ticket{
		EventName: "  Concert  ",
		Seat:      " A1 ",
		Price:     1500,
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if id == "" {
		t.Fatal("Create returned empty id")
	}

	got, err := svc.GetByID(ctx, id)
	if err != nil {
		t.Fatalf("GetByID returned error: %v", err)
	}
	if got.ID != id || got.EventName != "Concert" || got.Seat != "A1" {
		t.Errorf("unexpected ticket: %+v", got)
	}
	if got.Price != 1500 || got.Sold {
		t.Errorf("unexpected price or sold flag: %+v", got)
	}
}

func TestCreateInvalidTicket(t *testing.T) {
	svc := newService()
	tests := []struct {
		name   string
		ticket ticket.Ticket
	}{
		{"empty event", ticket.Ticket{Seat: "A1", Price: 100}},
		{"empty seat", ticket.Ticket{EventName: "Concert", Price: 100}},
		{"negative price", ticket.Ticket{EventName: "Concert", Seat: "A1", Price: -1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := svc.Create(context.Background(), tt.ticket); !errors.Is(err, ticket.ErrInvalidTicket) {
				t.Errorf("got %v, want %v", err, ticket.ErrInvalidTicket)
			}
		})
	}
}

func TestSellTicket(t *testing.T) {
	ctx := context.Background()
	svc := newService()

	id, err := svc.Create(ctx, ticket.Ticket{EventName: "Concert", Seat: "A1", Price: 1500})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if err := svc.Sell(ctx, id); err != nil {
		t.Fatalf("Sell returned error: %v", err)
	}
	got, err := svc.GetByID(ctx, id)
	if err != nil {
		t.Fatalf("GetByID returned error: %v", err)
	}
	if !got.Sold {
		t.Error("ticket must be sold")
	}
	if err := svc.Sell(ctx, id); !errors.Is(err, ticket.ErrAlreadySold) {
		t.Errorf("got %v, want %v", err, ticket.ErrAlreadySold)
	}
}

func TestUnknownTicket(t *testing.T) {
	ctx := context.Background()
	svc := newService()

	if _, err := svc.GetByID(ctx, "missing"); !errors.Is(err, ticket.ErrTicketNotFound) {
		t.Errorf("GetByID: got %v, want %v", err, ticket.ErrTicketNotFound)
	}
	if err := svc.Sell(ctx, "missing"); !errors.Is(err, ticket.ErrTicketNotFound) {
		t.Errorf("Sell: got %v, want %v", err, ticket.ErrTicketNotFound)
	}
}

func lintExample() {}
