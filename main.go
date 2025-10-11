package main

import (
	"context"
	"fmt"
	"os"

	"github.com/colin-mcl/expensio/backend/model"
	"github.com/colin-mcl/expensio/backend/server"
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

	ExpensioImpl := model.NewExpensioModel(conn)
	server := server.NewExpensioServer(ExpensioImpl)

	server.InitRoutes()
	server.Start()
}
