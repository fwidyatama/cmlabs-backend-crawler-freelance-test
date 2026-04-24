package playwright

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	pw "github.com/playwright-community/playwright-go"

	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/domain"
	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/usecase"
)

const (
	DefaultGotoTimeout    = 15 * time.Second
	DefaultNetworkIdleTTL = 10 * time.Second
)

type Renderer struct {
	driver         *pw.Playwright
	browser        pw.Browser
	gotoTimeout    time.Duration
	networkIdleTTL time.Duration
}

func Launch() (*Renderer, error) {
	driver, err := pw.Run()
	if err != nil {
		return nil, fmt.Errorf("start playwright: %w", err)
	}

	browser, err := driver.Chromium.Launch(pw.BrowserTypeLaunchOptions{
		Headless: pw.Bool(true),
		Args: []string{
			"--no-sandbox",
			"--disable-dev-shm-usage",
			"--disable-gpu",
		},
	})
	if err != nil {
		_ = driver.Stop()
		return nil, fmt.Errorf("launch chromium: %w", err)
	}

	return &Renderer{
		driver:         driver,
		browser:        browser,
		gotoTimeout:    DefaultGotoTimeout,
		networkIdleTTL: DefaultNetworkIdleTTL,
	}, nil
}

func (r *Renderer) Close() error {
	var errs []error
	if r.browser != nil {
		if err := r.browser.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if r.driver != nil {
		if err := r.driver.Stop(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (r *Renderer) IsConnected() bool {
	if r.browser == nil {
		return false
	}
	return r.browser.IsConnected()
}

func (r *Renderer) Render(ctx context.Context, targetURL, userAgent string) (*usecase.RenderResult, error) {
	if !r.IsConnected() {
		return nil, domain.ErrBrowserUnavailable
	}

	browserCtx, err := r.browser.NewContext(pw.BrowserNewContextOptions{
		UserAgent: pw.String(userAgent),
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrBrowserUnavailable, err)
	}
	defer browserCtx.Close()

	page, err := browserCtx.NewPage()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrBrowserUnavailable, err)
	}
	defer page.Close()

	done := make(chan renderOutcome, 1)
	go func() {
		done <- r.doRender(page, targetURL)
	}()

	select {
	case <-ctx.Done():
		return nil, domain.ErrRenderTimeout
	case outcome := <-done:
		return outcome.result, outcome.err
	}
}

type renderOutcome struct {
	result *usecase.RenderResult
	err    error
}

func (r *Renderer) doRender(page pw.Page, targetURL string) renderOutcome {
	gotoStart := time.Now()
	response, err := page.Goto(targetURL, pw.PageGotoOptions{
		WaitUntil: pw.WaitUntilStateLoad,
		Timeout:   pw.Float(float64(r.gotoTimeout.Milliseconds())),
	})
	if err != nil {
		if isTimeoutErr(err) {
			return renderOutcome{err: domain.ErrRenderTimeout}
		}
		return renderOutcome{err: fmt.Errorf("%w: %v", domain.ErrRenderFailed, err)}
	}
	ttfb := time.Since(gotoStart).Milliseconds()
	domLoaded := ttfb

	var warnings []string
	idleStart := time.Now()
	err = page.WaitForLoadState(pw.PageWaitForLoadStateOptions{
		State:   pw.LoadStateNetworkidle,
		Timeout: pw.Float(float64(r.networkIdleTTL.Milliseconds())),
	})
	networkIdleMs := int64(0)
	if err != nil {
		warnings = append(warnings, domain.WarnNetworkIdleTimeout)
	} else {
		networkIdleMs = time.Since(idleStart).Milliseconds()
	}

	html, err := page.Content()
	if err != nil {
		return renderOutcome{err: fmt.Errorf("%w: %v", domain.ErrRenderFailed, err)}
	}

	status := 200
	if response != nil {
		status = response.Status()
	}

	finalURL := page.URL()

	return renderOutcome{
		result: &usecase.RenderResult{
			HTML:       html,
			StatusCode: status,
			FinalURL:   finalURL,
			Timings: usecase.Timings{
				TimeToFirstByte:   ttfb,
				TimeToDOMLoaded:   domLoaded,
				TimeToNetworkIdle: networkIdleMs,
			},
			Warnings: warnings,
		},
	}
}

func isTimeoutErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "timeout") || strings.Contains(msg, "timed out")
}
