package repository

import (
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
	"order-service/internal/domain"
)

type sqliteRepo struct {
	db *sql.DB
}

func NewSqliteRepository(db *sql.DB) domain.OrderRepository {
	return &sqliteRepo{db: db}
}

func (r *sqliteRepo) Save(o *domain.Order) error {
	query := `INSERT OR REPLACE INTO orders (id, item, amount, status) VALUES (?, ?, ?, ?)`
	_, err := r.db.Exec(query, o.ID, o.Item, o.Amount, o.Status)
	return err
}

func (r *sqliteRepo) GetByID(id string) (*domain.Order, error) {
	row := r.db.QueryRow("SELECT id, item, amount, status FROM orders WHERE id = ?", id)
	o := &domain.Order{}
	err := row.Scan(&o.ID, &o.Item, &o.Amount, &o.Status)
	return o, err
}

func (r *sqliteRepo) GetByStatus(status string) ([]*domain.Order, error) {
	query := `SELECT id, item, amount, status FROM orders WHERE status = ?`
	rows, err := r.db.Query(query, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*domain.Order
	for rows.Next() {
		o := &domain.Order{}
		if err := rows.Scan(&o.ID, &o.Item, &o.Amount, &o.Status); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, nil
}
