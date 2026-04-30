# Microservices Order & Payment System

# 1) Clean Architecture Inside Services
Each service (`Order` and `Payment`) is divided into independent layers:
*Domain*:Core entities and repository interfaces (independent of any frameworks).
*UseCase*:Business logic (e.g., payment limits, order status transitions).
*Repository*:Data persistence using SQLite.
*Transport (HTTP)*:REST API implementation using the Gin framework.

# 2) Microservice Decomposition
*Separate Bounded Contexts*:The Order Service manages the product lifecycle, while the Payment Service handles transaction authorization.
*Database per Service*:To ensure loose coupling, each service owns its data.
     `orders.db` for Order Service
     `payments.db` for Payment Service
*Synchronous Communication*:Services communicate via REST over HTTP.

# Failure Handling
*Service Isolation*:If the Payment Service is down, the Order Service catches the connection error and marks the order status as `Payment Failed` instead of crashing.
*Validation*:Strict JSON binding and validation are implemented in the Transport layer to prevent processing malformed requests.

# How to Run
go run cmd/main.go

# Manual Start:
1. **Payment Service**:
   ```bash
   cd payment-service
   go mod tidy
   go run cmd/main.go
   
# API Examples (Postman)

URL: http://localhost:8080/orders
Body:
{
"item": "Laptop",
"amount": 50000.
}

# Check Payment Status (GET)

URL: http://localhost:8081/payments/{order_id}

URL:http://localhost:8080/orders?status=Success