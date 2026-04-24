package robotstxt

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	rtxt "github.com/temoto/robotstxt"
)

const DefaultTTL = 1 * time.Hour

type Clock interface {
	Now() time.Time
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

type Checker struct {
	client *http.Client
	ttl    time.Duration
	clock  Clock

	mu    sync.Mutex
	cache map[string]cachedEntry
}

type cachedEntry struct {
	data      *rtxt.RobotsData
	expiresAt time.Time
}

func New(client *http.Client) *Checker {
	if client == nil {
		client = http.DefaultClient
	}
	return &Checker{
		client: client,
		ttl:    DefaultTTL,
		clock:  realClock{},
		cache:  map[string]cachedEntry{},
	}
}

func (c *Checker) WithTTL(ttl time.Duration) *Checker {
	c.ttl = ttl
	return c
}

func (c *Checker) WithClock(clock Clock) *Checker {
	c.clock = clock
	return c
}

func (c *Checker) Allowed(ctx context.Context, rawURL, userAgent string) (bool, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return true, nil
	}

	origin := u.Scheme + "://" + u.Host
	path := u.Path
	if path == "" {
		path = "/"
	}
	if u.RawQuery != "" {
		path += "?" + u.RawQuery
	}

	data, err := c.getOrFetch(ctx, origin)
	if err != nil {
		return true, nil
	}

	group := data.FindGroup(userAgent)
	if group == nil {
		return true, nil
	}
	return group.Test(path), nil
}

func (c *Checker) getOrFetch(ctx context.Context, origin string) (*rtxt.RobotsData, error) {
	now := c.clock.Now()

	c.mu.Lock()
	entry, ok := c.cache[origin]
	c.mu.Unlock()

	if ok && now.Before(entry.expiresAt) {
		return entry.data, nil
	}

	data := c.fetch(ctx, origin)

	c.mu.Lock()
	c.cache[origin] = cachedEntry{
		data:      data,
		expiresAt: now.Add(c.ttl),
	}
	c.mu.Unlock()

	return data, nil
}

func (c *Checker) fetch(ctx context.Context, origin string) *rtxt.RobotsData {
	req, err := http.NewRequestWithContext(ctx, "GET", origin+"/robots.txt", nil)
	if err != nil {
		return emptyAllowAll()
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return emptyAllowAll()
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return emptyAllowAll()
	}

	data, err := rtxt.FromStatusAndBytes(resp.StatusCode, body)
	if err != nil {
		return emptyAllowAll()
	}
	return data
}

func emptyAllowAll() *rtxt.RobotsData {
	data, _ := rtxt.FromStatusAndString(http.StatusOK, "")
	return data
}
