package httphandler

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/response"
)

func decodeJSON(w http.ResponseWriter, r *http.Request, out any) bool {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_body", "cannot read request body")
		return false
	}
	if err := json.Unmarshal(body, out); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_json", "invalid JSON payload")
		return false
	}
	return true
}
