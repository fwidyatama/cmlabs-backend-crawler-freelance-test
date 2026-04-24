package httphandler

import (
	"errors"
	"net/http"

	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/domain"
)

func mapErr(err error) (status int, code string) {
	switch {
	case errors.Is(err, domain.ErrInvalidURL):
		return http.StatusBadRequest, "invalid_url"
	case errors.Is(err, domain.ErrBlockedByRobots):
		return http.StatusForbidden, "blocked_by_robots"
	case errors.Is(err, domain.ErrRenderTimeout):
		return http.StatusGatewayTimeout, "render_timeout"
	case errors.Is(err, domain.ErrBrowserUnavailable):
		return http.StatusServiceUnavailable, "browser_unavailable"
	case errors.Is(err, domain.ErrUnsupportedContent):
		return http.StatusUnsupportedMediaType, "unsupported_content"
	case errors.Is(err, domain.ErrResponseTooLarge):
		return http.StatusRequestEntityTooLarge, "response_too_large"
	case errors.Is(err, domain.ErrRenderFailed):
		return http.StatusBadGateway, "render_failed"
	default:
		return http.StatusInternalServerError, "internal_error"
	}
}
