package robotstxt_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/robotstxt"
)

type stubClock struct {
	t time.Time
}

func (c *stubClock) Now() time.Time { return c.t }

var _ = Describe("Robots Checker", func() {
	var (
		ctx     context.Context
		hits    int32
		handler http.HandlerFunc
		server  *httptest.Server
	)

	BeforeEach(func() {
		ctx = context.Background()
		atomic.StoreInt32(&hits, 0)
		handler = func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&hits, 1)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("User-agent: *\nDisallow: /private\nAllow: /\n"))
		}
		server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			handler(w, r)
		}))
	})

	AfterEach(func() {
		server.Close()
	})

	It("allows paths not disallowed", func() {
		c := robotstxt.New(server.Client())
		allowed, err := c.Allowed(ctx, server.URL+"/public", "cmlabs-crawler-test/1.0")
		Expect(err).ToNot(HaveOccurred())
		Expect(allowed).To(BeTrue())
	})

	It("blocks disallowed paths", func() {
		c := robotstxt.New(server.Client())
		allowed, err := c.Allowed(ctx, server.URL+"/private", "cmlabs-crawler-test/1.0")
		Expect(err).ToNot(HaveOccurred())
		Expect(allowed).To(BeFalse())
	})

	It("defaults to allow when robots.txt returns 404", func() {
		handler = func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}
		c := robotstxt.New(server.Client())
		allowed, err := c.Allowed(ctx, server.URL+"/anything", "cmlabs-crawler-test/1.0")
		Expect(err).ToNot(HaveOccurred())
		Expect(allowed).To(BeTrue())
	})

	It("defaults to allow on 5xx response", func() {
		handler = func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}
		c := robotstxt.New(server.Client())
		allowed, err := c.Allowed(ctx, server.URL+"/anything", "cmlabs-crawler-test/1.0")
		Expect(err).ToNot(HaveOccurred())
		Expect(allowed).To(BeTrue())
	})

	It("respects user-agent specific rules", func() {
		handler = func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(
				"User-agent: badbot\nDisallow: /\n\nUser-agent: *\nDisallow:\n",
			))
		}
		c := robotstxt.New(server.Client())
		allowed, err := c.Allowed(ctx, server.URL+"/", "badbot")
		Expect(err).ToNot(HaveOccurred())
		Expect(allowed).To(BeFalse())

		allowed, err = c.Allowed(ctx, server.URL+"/", "friendlybot")
		Expect(err).ToNot(HaveOccurred())
		Expect(allowed).To(BeTrue())
	})

	It("caches robots.txt and skips re-fetch within TTL", func() {
		c := robotstxt.New(server.Client())

		_, _ = c.Allowed(ctx, server.URL+"/a", "ua")
		_, _ = c.Allowed(ctx, server.URL+"/b", "ua")
		_, _ = c.Allowed(ctx, server.URL+"/c", "ua")

		Expect(atomic.LoadInt32(&hits)).To(Equal(int32(1)))
	})

	It("re-fetches after TTL expires", func() {
		clock := &stubClock{t: time.Unix(0, 0)}
		c := robotstxt.New(server.Client()).WithTTL(time.Minute).WithClock(clock)

		_, _ = c.Allowed(ctx, server.URL+"/a", "ua")
		clock.t = clock.t.Add(2 * time.Minute)
		_, _ = c.Allowed(ctx, server.URL+"/b", "ua")

		Expect(atomic.LoadInt32(&hits)).To(Equal(int32(2)))
	})

	It("returns allowed=true for malformed URL input", func() {
		c := robotstxt.New(server.Client())
		allowed, err := c.Allowed(ctx, "://bad-url", "ua")
		Expect(err).ToNot(HaveOccurred())
		Expect(allowed).To(BeTrue())
	})
})
