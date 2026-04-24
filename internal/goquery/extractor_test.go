package goquery_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/goquery"
)

const ssrSimpleHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <title>SSR Simple Page</title>
  <meta name="description" content="A simple SSR page for testing.">
  <meta name="robots" content="index,follow">
  <link rel="canonical" href="https://example.com/ssr-simple">
  <meta property="og:title" content="SSR OG Title">
  <meta property="og:description" content="SSR OG Desc">
  <meta property="og:image" content="https://example.com/og.png">
</head>
<body>
  <h1>Main Heading</h1>
  <h2>Subheading A</h2>
  <h2>Subheading B</h2>
  <a href="/about">About</a>
  <a href="https://example.com/contact">Contact</a>
  <a href="https://external.com/page">External</a>
  <a href="#anchor">Anchor</a>
  <a href="mailto:hi@example.com">Email</a>
</body>
</html>`

const spaEmptyHTML = `<!DOCTYPE html>
<html>
<head><title></title></head>
<body><div id="app"></div></body>
</html>`

const multiH1HTML = `<!DOCTYPE html>
<html>
<head><title>Multi H1</title></head>
<body>
  <h1>First</h1>
  <h1>Second</h1>
  <h1>Third</h1>
</body>
</html>`

const malformedHTML = `<html><head><title>Broken</head><body><p>Unclosed paragraph<h1>Still parses</body>`

const relativeCanonicalHTML = `<!DOCTYPE html>
<html>
<head>
  <title>Relative</title>
  <link rel="canonical" href="/canonical-path">
</head>
<body></body>
</html>`

var _ = Describe("Extractor.ExtractMetadata", func() {
	var extractor *goquery.Extractor

	BeforeEach(func() {
		extractor = goquery.New()
	})

	Context("on a well-formed SSR page", func() {
		It("extracts title", func() {
			m, err := extractor.ExtractMetadata(ssrSimpleHTML, "https://example.com/ssr-simple")
			Expect(err).ToNot(HaveOccurred())
			Expect(m.Title).To(Equal("SSR Simple Page"))
		})

		It("extracts meta description", func() {
			m, _ := extractor.ExtractMetadata(ssrSimpleHTML, "https://example.com/ssr-simple")
			Expect(m.MetaDescription).To(Equal("A simple SSR page for testing."))
		})

		It("extracts robots directive", func() {
			m, _ := extractor.ExtractMetadata(ssrSimpleHTML, "https://example.com/ssr-simple")
			Expect(m.Robots).To(Equal("index,follow"))
		})

		It("extracts canonical", func() {
			m, _ := extractor.ExtractMetadata(ssrSimpleHTML, "https://example.com/ssr-simple")
			Expect(m.Canonical).To(Equal("https://example.com/ssr-simple"))
		})

		It("extracts lang", func() {
			m, _ := extractor.ExtractMetadata(ssrSimpleHTML, "https://example.com/ssr-simple")
			Expect(m.Lang).To(Equal("en"))
		})

		It("extracts H1 and H2 arrays", func() {
			m, _ := extractor.ExtractMetadata(ssrSimpleHTML, "https://example.com/ssr-simple")
			Expect(m.H1).To(Equal([]string{"Main Heading"}))
			Expect(m.H2).To(ConsistOf("Subheading A", "Subheading B"))
		})

		It("extracts Open Graph properties", func() {
			m, _ := extractor.ExtractMetadata(ssrSimpleHTML, "https://example.com/ssr-simple")
			Expect(m.OpenGraph).To(HaveKeyWithValue("og:title", "SSR OG Title"))
			Expect(m.OpenGraph).To(HaveKeyWithValue("og:description", "SSR OG Desc"))
			Expect(m.OpenGraph).To(HaveKeyWithValue("og:image", "https://example.com/og.png"))
		})
	})

	Context("on an empty SPA shell", func() {
		It("returns empty metadata without error", func() {
			m, err := extractor.ExtractMetadata(spaEmptyHTML, "https://example.com/spa")
			Expect(err).ToNot(HaveOccurred())
			Expect(m.Title).To(BeEmpty())
			Expect(m.MetaDescription).To(BeEmpty())
			Expect(m.H1).To(BeEmpty())
		})
	})

	Context("on malformed HTML", func() {
		It("does not panic", func() {
			Expect(func() {
				_, _ = extractor.ExtractMetadata(malformedHTML, "https://example.com")
			}).ToNot(Panic())
		})
	})

	Context("with multiple H1 elements", func() {
		It("captures all H1s in document order", func() {
			m, err := extractor.ExtractMetadata(multiH1HTML, "https://example.com")
			Expect(err).ToNot(HaveOccurred())
			Expect(m.H1).To(Equal([]string{"First", "Second", "Third"}))
		})
	})

	Context("with a relative canonical", func() {
		It("resolves against base URL", func() {
			m, err := extractor.ExtractMetadata(relativeCanonicalHTML, "https://example.com/page")
			Expect(err).ToNot(HaveOccurred())
			Expect(m.Canonical).To(Equal("https://example.com/canonical-path"))
		})
	})
})

var _ = Describe("Extractor.ExtractLinks", func() {
	var extractor *goquery.Extractor

	BeforeEach(func() {
		extractor = goquery.New()
	})

	It("resolves relative hrefs to absolute URLs", func() {
		links, err := extractor.ExtractLinks(ssrSimpleHTML, "https://example.com/ssr-simple", false)
		Expect(err).ToNot(HaveOccurred())
		Expect(links).To(ContainElement("https://example.com/about"))
		Expect(links).To(ContainElement("https://example.com/contact"))
	})

	It("filters to same host when sameHostOnly=true", func() {
		links, err := extractor.ExtractLinks(ssrSimpleHTML, "https://example.com/ssr-simple", true)
		Expect(err).ToNot(HaveOccurred())
		Expect(links).ToNot(ContainElement(ContainSubstring("external.com")))
	})

	It("includes external when sameHostOnly=false", func() {
		links, err := extractor.ExtractLinks(ssrSimpleHTML, "https://example.com/ssr-simple", false)
		Expect(err).ToNot(HaveOccurred())
		Expect(links).To(ContainElement("https://external.com/page"))
	})

	It("skips mailto, tel, javascript, and fragment-only hrefs", func() {
		links, err := extractor.ExtractLinks(ssrSimpleHTML, "https://example.com/ssr-simple", false)
		Expect(err).ToNot(HaveOccurred())
		for _, l := range links {
			Expect(l).ToNot(HavePrefix("mailto:"))
			Expect(l).ToNot(HavePrefix("tel:"))
			Expect(l).ToNot(HavePrefix("javascript:"))
			Expect(l).ToNot(HavePrefix("#"))
		}
	})

	It("deduplicates identical URLs", func() {
		html := `<html><body>
			<a href="/x">1</a>
			<a href="/x">2</a>
			<a href="https://example.com/x">3</a>
		</body></html>`
		links, err := extractor.ExtractLinks(html, "https://example.com", false)
		Expect(err).ToNot(HaveOccurred())
		Expect(links).To(HaveLen(1))
	})

	It("strips fragment from resolved URLs", func() {
		html := `<html><body><a href="/a#section">x</a></body></html>`
		links, err := extractor.ExtractLinks(html, "https://example.com", false)
		Expect(err).ToNot(HaveOccurred())
		Expect(links).To(Equal([]string{"https://example.com/a"}))
	})
})
