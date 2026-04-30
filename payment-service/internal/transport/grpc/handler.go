package grpc

import (
	"context"
	"time"

	"payment-service/internal/domain"

	"github.com/Almukhammed77/order-payment-generated/payment"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type PaymentServer struct {
	payment.UnimplementedPaymentServiceServer
	repo domain.Repository
}

func NewPaymentServer(r domain.Repository) *PaymentServer {
	return &PaymentServer{repo: r}
}

func (s *PaymentServer) ProcessPayment(ctx context.Context, req *payment.PaymentRequest) (*payment.PaymentResponse, error) {
	return &payment.PaymentResponse{
		Status:        "Success",
		TransactionId: "TX-" + req.OrderId,
	}, nil
}

func (s *PaymentServer) SubscribeToOrderUpdates(req *payment.OrderRequest, stream payment.PaymentService_SubscribeToOrderUpdatesServer) error {
	statuses := []string{"Pending", "Processing", "Success"}
	for _, st := range statuses {
		time.Sleep(1 * time.Second)
		_ = stream.Send(&payment.OrderStatusUpdate{
			OrderId:   req.OrderId,
			Status:    st,
			UpdatedAt: timestamppb.Now(),
		})
	}
	return nil
}

func (s *PaymentServer) GetPaymentStats(ctx context.Context, req *payment.GetPaymentStatsRequest) (*payment.PaymentStats, error) {
	total, auth, decl, sum, err := s.repo.GetStats()
	if err != nil {
		return nil, err
	}
	return &payment.PaymentStats{
		TotalCount:      total,
		AuthorizedCount: auth,
		DeclinedCount:   decl,
		TotalAmount:     sum,
	}, nil
}
