package domain

import "time"

type OrderStatus string

const (
	OrderPending   OrderStatus = "PENDING"
	OrderCompleted OrderStatus = "COMPLETED"
	OrderFailed    OrderStatus = "FAILED"
)

type Order struct {
	ID          string
	UserID      string
	TicketID    string
	Status      OrderStatus
	CreatedAt   time.Time
	Idempotency string // Prevents duplicate network processing
}

type OrderRepository interface {
	Create(order *Order) error
	UpdateStatus(orderID string, status OrderStatus) error
}