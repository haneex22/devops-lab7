package repository_test

import (
	"context"
	"errors"
	"testing"

	"example.com/ticket-service/repository"
	"example.com/ticket-service/ticket"
)

func TestMemoryRepository(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemoryRepository()
	item := ticket.Ticket{ID: "1", EventName: "Concert", Seat: "A1", Price: 1500}

	if err := repo.CreateTicket(ctx, item); err != nil {
		t.Fatalf("CreateTicket returned error: %v", err)
	}
	got, err := repo.GetTicketByID(ctx, "1")
	if err != nil {
		t.Fatalf("GetTicketByID returned error: %v", err)
	}
	if got != item {
		t.Errorf("got %+v, want %+v", got, item)
	}

	if err := repo.SellTicket(ctx, "1"); err != nil {
		t.Fatalf("SellTicket returned error: %v", err)
	}
	got, err = repo.GetTicketByID(ctx, "1")
	if err != nil {
		t.Fatalf("GetTicketByID returned error: %v", err)
	}
	if !got.Sold {
		t.Error("ticket must be sold")
	}
	if err := repo.SellTicket(ctx, "1"); !errors.Is(err, ticket.ErrAlreadySold) {
		t.Errorf("got %v, want %v", err, ticket.ErrAlreadySold)
	}

	if _, err := repo.GetTicketByID(ctx, "2"); !errors.Is(err, ticket.ErrTicketNotFound) {
		t.Errorf("got %v, want %v", err, ticket.ErrTicketNotFound)
	}
	if err := repo.SellTicket(ctx, "2"); !errors.Is(err, ticket.ErrTicketNotFound) {
		t.Errorf("got %v, want %v", err, ticket.ErrTicketNotFound)
	}
}
