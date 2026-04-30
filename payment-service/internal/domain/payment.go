package domain

type Payment struct {
	ID            string `json:"id"`
	OrderID       string `json:"order_id"`
	TransactionID string `json:"transaction_id"`
	Amount        int64  `json:"amount"`
	Status        string `json:"status"`
}

type Repository interface {
	Save(p *Payment) error
	GetByOrderID(id string) (*Payment, error)
	GetStats() (int64, int64, int64, int64, error)
}
