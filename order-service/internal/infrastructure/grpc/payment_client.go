package grpc

import (
	"context"
	"io"
	"log"

	"github.com/Almukhammed77/order-payment-generated/payment"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type PaymentClient struct {
	client payment.PaymentServiceClient
}

func NewPaymentClient(addr string) *PaymentClient {
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Could not connect to payment service: %v", err)
	}

	return &PaymentClient{
		client: payment.NewPaymentServiceClient(conn),
	}
}

func (p *PaymentClient) Pay(orderID string, amount float64) (*payment.PaymentResponse, error) {
	return p.client.ProcessPayment(context.Background(), &payment.PaymentRequest{
		OrderId: orderID,
		Amount:  int64(amount),
	})
}

func (p *PaymentClient) SubscribeToUpdates(orderID string) {
	req := &payment.OrderRequest{OrderId: orderID}

	stream, err := p.client.SubscribeToOrderUpdates(context.Background(), req)
	if err != nil {
		log.Printf("Не удалось подписаться на обновления: %v", err)
		return
	}

	go func() {
		log.Printf("Подписка на статус заказа %s оформлена", orderID)
		for {
			update, err := stream.Recv()
			if err == io.EOF {
				log.Printf("Поток обновлений для заказа %s завершен", orderID)
				break
			}
			if err != nil {
				log.Printf("Ошибка при получении стрима: %v", err)
				break
			}
			log.Printf("[STREAM] Заказ %s поменял статус на: %s (%v)",
				update.OrderId, update.Status, update.UpdatedAt.AsTime())
		}
	}()

}
func (c *PaymentClient) GetStatistics(ctx context.Context) (*payment.PaymentStats, error) {
	return c.client.GetPaymentStats(ctx, &payment.GetPaymentStatsRequest{})
}
