package main

import (
	"database/sql"
	"log"
	"os"

	"payment-service/internal/repository"
	"payment-service/internal/transport/http"
	"payment-service/internal/usecase"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3" // Драйвер для SQLite
)

func main() {
	db, err := sql.Open("sqlite3", "./payments.db")
	if err != nil {
		log.Fatalf("Failed to open source data: %v", err)
	}
	defer db.Close()

	migration, err := os.ReadFile("migrations/0001_init.sql")
	if err != nil {
		log.Printf("Warning: Migration file not found, using built-in query: %v", err)
		query := `
		CREATE TABLE IF NOT EXISTS payments (
			id TEXT PRIMARY KEY,
			order_id TEXT NOT NULL,
			transaction_id TEXT NOT NULL,
			amount INTEGER NOT NULL,
			status TEXT NOT NULL
		);`
		if _, err := db.Exec(query); err != nil {
			log.Fatal("Error creating table:", err)
		}
	} else {
		if _, err := db.Exec(string(migration)); err != nil {
			log.Fatal("Migration failed:", err)
		}
	}

	repo := repository.NewSqliteRepository(db)
	paymentUC := usecase.NewPaymentUseCase(repo)
	handler := http.NewPaymentHandler(paymentUC)

	r := gin.Default()

	r.POST("/payments", handler.ProcessPayment)
	r.GET("/payments/:order_id", handler.GetStatus)

	log.Println("Launching Payment Service on port :8081")
	if err := r.Run(":8081"); err != nil {
		log.Fatal("Server crashed:", err)
	}
}
