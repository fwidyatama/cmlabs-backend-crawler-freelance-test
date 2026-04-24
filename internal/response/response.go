package response

import (
	"encoding/json"
	"net/http"

	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/types"
)

func JSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func Error(w http.ResponseWriter, status int, code, msg string) {
	JSON(w, status, types.ErrorResponse{Error: msg, Code: code})
}
