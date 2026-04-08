package usecase

import (
	"bytes"
	"encoding/json"
	"net/http"
	"order-service/internal/domain"

	"github.com/google/uuid"
)

type OrderUseCase struct {
	repo domain.OrderRepository
}

func NewOrderUseCase(r domain.OrderRepository) *OrderUseCase {
	return &OrderUseCase{repo: r}
}

func (u *OrderUseCase) CreateOrder(item string, amount int64) (*domain.Order, error) {
	order := &domain.Order{
		ID:     uuid.New().String(),
		Item:   item,
		Amount: amount,
		Status: "Pending",
	}

	paymentData := map[string]interface{}{
		"order_id": order.ID,
		"amount":   order.Amount,
	}
	jsonData, _ := json.Marshal(paymentData)

	resp, err := http.Post("http://localhost:8081/payments", "application/json", bytes.NewBuffer(jsonData))

	if err != nil || resp.StatusCode != http.StatusOK {
		order.Status = "Payment Failed"
	} else {
		var paymentResp struct {
			Status string `json:"status"`
		}
		json.NewDecoder(resp.Body).Decode(&paymentResp)

		if paymentResp.Status == "Authorized" {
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
