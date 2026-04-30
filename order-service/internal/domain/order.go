package domain

import "errors"

type Order struct {
	ID     string `json:"id"`
	Item   string `json:"item"`
	Amount int64  `json:"amount"`
	Status string `json:"status"`
}

type OrderRepository interface {
	Save(order *Order) error
	GetByID(id string) (*Order, error)
	GetByStatus(status string) ([]*Order, error)
}

var ErrInvalidStatus = errors.New("invalid status")
