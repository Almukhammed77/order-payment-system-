package main

import (
	"database/sql"
	"log"
	"net/http"

	"order-service/internal/domain"
	"order-service/internal/infrastructure/grpc"
	"order-service/internal/repository"
	"order-service/internal/usecase"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db, err := sql.Open("sqlite3", "./orders.db")
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}
	defer db.Close()

	_, _ = db.Exec(`CREATE TABLE IF NOT EXISTS orders (
       id TEXT PRIMARY KEY,
       item TEXT NOT NULL,
       amount INTEGER NOT NULL,
       status TEXT NOT NULL
    )`)

	payClient := grpc.NewPaymentClient("localhost:50051")

	repo := repository.NewSqliteRepository(db)

	uc := usecase.NewOrderUseCase(repo, payClient)

	r := gin.Default()

	r.POST("/orders", func(c *gin.Context) {
		var req struct {
			Item   string `json:"item" binding:"required"`
			Amount int64  `json:"amount" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		order, err := uc.CreateOrder(req.Item, req.Amount)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if order.Status == "Success" {
			log.Printf("Starting stream updates for order: %s", order.ID)
			payClient.SubscribeToUpdates(order.ID)
		}

		c.JSON(http.StatusOK, order)
	})

	r.GET("/orders", func(c *gin.Context) {
		status := c.Query("status")

		if status == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "status parameter is required"})
			return
		}

		orders, err := uc.GetOrdersByStatus(status)
		if err != nil {
			if err == domain.ErrInvalidStatus {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "invalid status: must be one of Pending, Success, Declined, Payment Failed",
				})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if len(orders) == 0 {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "no orders found with status: " + status,
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{"orders": orders})
	})

	r.GET("/admin/payment-stats", func(c *gin.Context) {
		stats, err := payClient.GetStatistics(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get stats: " + err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"total_count":      stats.TotalCount,
			"authorized_count": stats.AuthorizedCount,
			"declined_count":   stats.DeclinedCount,
			"total_amount":     stats.TotalAmount,
		})
	})

	log.Println("Order Service running on port :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Server crashed:", err)
	}
}
