package domain

import "errors"

var (
	ErrInvalidURL         = errors.New("invalid url")
	ErrBlockedByRobots    = errors.New("blocked by robots.txt")
	ErrRenderTimeout      = errors.New("render timeout")
	ErrRenderFailed       = errors.New("render failed")
	ErrBrowserUnavailable = errors.New("browser unavailable")
	ErrUnsupportedContent = errors.New("unsupported content type")
	ErrResponseTooLarge   = errors.New("response too large")
)
