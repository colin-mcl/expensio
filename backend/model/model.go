package model

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ExpensioModel interface {
	GetAllBudgets() ([]Budget, error)
}

type Budget struct {
	ID        int
	Category  string
	Amount    float64
	CreatedAt time.Time
}

type ExpensioImpl struct {
	pgxpool *pgxpool.Pool
}

func NewExpensioModel(pgxpool *pgxpool.Pool) ExpensioModel {
	return &ExpensioImpl{pgxpool: pgxpool}
}

func (e *ExpensioImpl) GetAllBudgets() ([]Budget, error) {
	rows, err := e.pgxpool.Query(context.Background(), "SELECT id, category, amount, created_at FROM expensio.budgets")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var budgets []Budget
	for rows.Next() {
		var b Budget
		if err := rows.Scan(&b.ID, &b.Category, &b.Amount, &b.CreatedAt); err != nil {
			return nil, err
		}
		budgets = append(budgets, b)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}
	return budgets, nil
}
