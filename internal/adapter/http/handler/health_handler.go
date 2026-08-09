package handler

import (
	"net/http"

	"github.com/hp/expense-share/internal/adapter/http/dto"
)

func Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, dto.HealthResponse{Status: "ok"})
}
