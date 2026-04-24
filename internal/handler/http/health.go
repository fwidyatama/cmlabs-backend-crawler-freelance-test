package httphandler

import (
	"log/slog"
	"net/http"

	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/response"
	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/types"
)

type BrowserStatus interface {
	IsConnected() bool
}

type HealthHandler struct {
	browser BrowserStatus
	logger  *slog.Logger
}

func NewHealthHandler(browser BrowserStatus, logger *slog.Logger) *HealthHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &HealthHandler{browser: browser, logger: logger}
}

func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	resp := types.HealthResponse{Status: "ok", Browser: "connected"}
	code := http.StatusOK
	if h.browser != nil && !h.browser.IsConnected() {
		resp.Status = "degraded"
		resp.Browser = "disconnected"
		code = http.StatusServiceUnavailable
	}
	response.JSON(w, code, resp)
}
