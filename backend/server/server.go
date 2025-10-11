package server

import (
	"fmt"
	"log"
	"net/http"

	"github.com/colin-mcl/expensio/backend/model"
)

type ExpensioServer struct {
	model model.ExpensioModel
}

func NewExpensioServer(model model.ExpensioModel) *ExpensioServer {
	return &ExpensioServer{
		model: model,
	}
}

func (s *ExpensioServer) InitRoutes() {
	http.HandleFunc("/budgets", s.handleBudgets)
}

func (s *ExpensioServer) Start() {
	log.Println("Starting server on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func (s *ExpensioServer) handleBudgets(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	budgets, err := s.model.GetAllBudgets()
	if err != nil {
		http.Error(w, "Failed to fetch budgets", http.StatusInternalServerError)
		return
	}
	for _, b := range budgets {
		_, _ = w.Write([]byte(
			fmt.Sprintf("ID: %d, Category: %s, Amount: %.2f, CreatedAt: %s\n",
				b.ID, b.Category, b.Amount, b.CreatedAt.String())))
	}
}
