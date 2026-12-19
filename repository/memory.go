package repository

import (
	"context"
	"sync"

	"example.com/ticket-service/ticket"
)

type memoryRepository struct {
	mu      sync.RWMutex
	tickets map[string]ticket.Ticket
}

func NewMemoryRepository() ticket.Repository {
	return &memoryRepository{
		tickets: make(map[string]ticket.Ticket),
	}
}

func (r *memoryRepository) CreateTicket(_ context.Context, t ticket.Ticket) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tickets[t.ID] = t
	return nil
}

func (r *memoryRepository) GetTicketByID(_ context.Context, id string) (ticket.Ticket, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.tickets[id]
	if !ok {
		return ticket.Ticket{}, ticket.ErrTicketNotFound
	}
	return t, nil
}

func (r *memoryRepository) SellTicket(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tickets[id]
	if !ok {
		return ticket.ErrTicketNotFound
	}
	if t.Sold {
		return ticket.ErrAlreadySold
	}
	t.Sold = true
	r.tickets[id] = t
	return nil
}
