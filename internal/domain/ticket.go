package domain

import "time"

type TicketStatus string

const (
	statusAvailable TicketStatus = "AVAILABLE"
	statusHeld      TicketStatus = "HELD"
	statusSold      TicketStatus = "SOLD"
)

type Ticket struct {
	ID         string       `json:"id"`
	SeatNumber string       `json:"seat_number"`
	Status     TicketStatus `json:"status"`
	HeldUntil time.Time    `json:"held_until,omitempty"`
}

type TicketRepository interface {
	Hold(ticketID string, holdDuration time.Duration) error
	Commit(ticketID string) error
	Release(ticketID string) error
}