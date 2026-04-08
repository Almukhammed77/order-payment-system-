package repository

import (
	"database/sql"
	"payment-service/internal/domain"

	_ "github.com/mattn/go-sqlite3"
)

type sqliteRepo struct {
	db *sql.DB
}

func NewSqliteRepository(db *sql.DB) domain.Repository {
	return &sqliteRepo{db: db}
}

func (r *sqliteRepo) Save(p *domain.Payment) error {
	query := `INSERT INTO payments (id, order_id, transaction_id, amount, status) VALUES (?, ?, ?, ?, ?)`
	_, err := r.db.Exec(query, p.ID, p.OrderID, p.TransactionID, p.Amount, p.Status)
	return err
}

func (r *sqliteRepo) GetByOrderID(orderID string) (*domain.Payment, error) {
	query := `SELECT id, order_id, transaction_id, amount, status FROM payments WHERE order_id = ?`
	row := r.db.QueryRow(query, orderID)
	p := &domain.Payment{}
	err := row.Scan(&p.ID, &p.OrderID, &p.TransactionID, &p.Amount, &p.Status)
	return p, err
}
