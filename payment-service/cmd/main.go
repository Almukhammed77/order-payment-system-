package main

import (
	"database/sql"
	"log"
	"net"

	"payment-service/internal/repository"
	myGrpc "payment-service/internal/transport/grpc"

	"github.com/Almukhammed77/order-payment-generated/payment"
	_ "github.com/mattn/go-sqlite3"
	"google.golang.org/grpc"
)

func main() {
	db, _ := sql.Open("sqlite3", "./payments.db")
	repo := repository.NewSqliteRepository(db)

	lis, _ := net.Listen("tcp", ":50051")
	s := grpc.NewServer()

	payment.RegisterPaymentServiceServer(s, myGrpc.NewPaymentServer(repo))

	log.Println("Server started on :50051")
	s.Serve(lis)
}
