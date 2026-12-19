package ticket

import "errors"

var (
	ErrTicketNotFound = errors.New("ticket not found")
	ErrInvalidTicket  = errors.New("event_name and seat are required; price must be non-negative")
	ErrAlreadySold    = errors.New("ticket is already sold")
)
