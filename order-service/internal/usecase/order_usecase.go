package usecase

import (
	"log"
	"order-service/internal/domain"
	"order-service/internal/infrastructure/grpc"

	"github.com/google/uuid"
)

type OrderUseCase struct {
	repo          domain.OrderRepository
	paymentClient *grpc.PaymentClient
}

func NewOrderUseCase(r domain.OrderRepository, p *grpc.PaymentClient) *OrderUseCase {
	return &OrderUseCase{
		repo:          r,
		paymentClient: p,
	}
}

func (u *OrderUseCase) CreateOrder(item string, amount int64) (*domain.Order, error) {
	order := &domain.Order{
		ID:     uuid.New().String(),
		Item:   item,
		Amount: amount,
		Status: "Pending",
	}

	resp, err := u.paymentClient.Pay(order.ID, float64(order.Amount))

	if err != nil {
		log.Printf("gRPC error: %v", err)
		order.Status = "Payment Failed"
	} else {
		if resp.Status == "Success" || resp.Status == "Authorized" {
			order.Status = "Success"
		} else {
			order.Status = "Declined"
		}
	}

	err = u.repo.Save(order)
	return order, err
}

func (u *OrderUseCase) GetOrdersByStatus(status string) ([]*domain.Order, error) {
	validStatuses := map[string]bool{
		"Pending":        true,
		"Success":        true,
		"Declined":       true,
		"Payment Failed": true,
	}

	if !validStatuses[status] {
		return nil, domain.ErrInvalidStatus
	}

	return u.repo.GetByStatus(status)
}
