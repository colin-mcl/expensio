package main

import (
	"context"
	"fmt"
	"os"

	"github.com/colin-mcl/expensio/backend/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Thoughts for design:
// One class will handle all the database operations
//   - Connect to the database
//   - CRUD operations for users, expenses, categories, budgets
//
// One class is the web server
//   - Handle HTTP requests and responses
//   - Route requests to appropriate handlers
//
// One class is the authentication handler
//   - Handle user registration and login
//   - Manage sessions and tokens
//
// One class is the expense manager
//   - Handle expense tracking and management
//   - Generate reports and summaries
func main() {
	conn_string := "user=admin password=admin dbname=expensio_db host=localhost port=5432 sslmode=disable"
	conn, err := pgxpool.New(context.Background(), conn_string)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()
	var greeting string
	err = conn.QueryRow(context.Background(), "select 'Hello, world!'").Scan(&greeting)
	if err != nil {
		fmt.Fprintf(os.Stderr, "QueryRow failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(greeting)
	ExpensioImpl := model.NewExpensioModel(conn)
	budgets, err := ExpensioImpl.GetAllBudgets()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching budgets: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Budgets: %+v\n", budgets)

}
