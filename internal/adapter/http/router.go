package httpadapter

import (
	"log/slog"
	"net/http"

	"github.com/hp/expense-share/internal/adapter/auth"
	"github.com/hp/expense-share/internal/adapter/http/handler"
	"github.com/hp/expense-share/internal/adapter/http/middleware"
	"github.com/hp/expense-share/internal/service"
)

// Dependencies groups services for the HTTP layer.
type Dependencies struct {
	Users       *service.UserService
	Groups      *service.GroupService
	Expenses    *service.ExpenseService
	Balances    *service.BalanceService
	Settlements *service.SettlementService
	Auth        auth.Middleware
	Log         *slog.Logger
}

// NewRouter builds the API mux with routes and middleware.
func NewRouter(deps Dependencies) http.Handler {
	mux := http.NewServeMux()

	users := handler.NewUserHandler(deps.Users)
	groups := handler.NewGroupHandler(deps.Groups)
	expenses := handler.NewExpenseHandler(deps.Expenses)
	balances := handler.NewBalanceHandler(deps.Balances)
	settlements := handler.NewSettlementHandler(deps.Settlements)

	mux.HandleFunc("GET /health", handler.Health)
	mux.HandleFunc("GET /api/v1/health", handler.Health)

	mux.HandleFunc("POST /api/v1/users", users.Create)
	mux.HandleFunc("GET /api/v1/users/{id}", users.Get)

	mux.HandleFunc("POST /api/v1/groups", groups.Create)
	mux.HandleFunc("GET /api/v1/groups/{id}", groups.Get)
	mux.HandleFunc("POST /api/v1/groups/{id}/members", groups.AddMembers)
	mux.HandleFunc("GET /api/v1/groups/{id}/members", groups.ListMembers)

	mux.HandleFunc("POST /api/v1/groups/{id}/expenses", expenses.Create)
	mux.HandleFunc("GET /api/v1/groups/{id}/expenses", expenses.ListByGroup)

	mux.HandleFunc("GET /api/v1/groups/{id}/balances", balances.GroupBalances)
	mux.HandleFunc("GET /api/v1/groups/{id}/balances/users/{userId}", balances.UserBalance)
	mux.HandleFunc("GET /api/v1/balances/between", balances.PairBalance)

	mux.HandleFunc("POST /api/v1/groups/{id}/settlements", settlements.Create)

	var h http.Handler = mux
	h = deps.Auth.Wrap(h)
	h = middleware.Logging(deps.Log)(h)
	h = middleware.CORS(h)
	return h
}
