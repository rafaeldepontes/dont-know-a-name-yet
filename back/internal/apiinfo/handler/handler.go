package handler

import (
	"encoding/json"
	"net/http"
)

type response struct {
	Message string `json:"message"`
	Status  string `json:"status"`
}

func Handle(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response{
		Message: "financial platform API",
		Status:  "ready",
	})
}
