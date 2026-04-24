# cmlabs Backend Crawler

HTTP API in Go that renders websites with a real headless browser (Chromium via Playwright) and returns the post-hydration HTML plus SEO metadata. Designed for SPAs, SSR, and PWAs where a raw `http.Get` returns empty shells.

Each crawl writes two files to `./output/`:

- `<host>__<slug>.html` - rendered DOM after network idle
- `<host>__<slug>.json` - metadata sidecar (same shape as the HTTP response, plus `links[]` and `crawled_at`)

## Run

```bash
make docker           # build image
make docker-run       # start on http://localhost:8080
```

Or locally (requires Go 1.25+):

```bash
make install-browsers # one-time: downloads Chromium (~150MB)
make run              # starts on http://localhost:8080
```

Config via env vars (or `.env` - see `.env.example`): `PORT=8080`, `OUTPUT_DIR=./output`, `MAX_CONCURRENT=3`.

---

## Endpoints

### `POST /crawl`

Render a single URL and return its extracted metadata.

Request:

```bash
curl -X POST http://localhost:8080/crawl \
  -H 'Content-Type: application/json' \
  -d '{"url": "https://cmlabs.co"}'
```

| field | type | default | description |
|---|---|---|---|
| `url` | string | required | URL to crawl (scheme optional - `https://` is prepended if missing) |
| `depth` | int | `0` | follow same-host links up to N hops (`0` = single page) |
| `ignore_robots` | bool | `false` | bypass robots.txt |
| `timeout_ms` | int | `30000` | per-page render budget |

Response 200:

```json
{
  "url": "https://cmlabs.co/en-id",
  "redirected_from": "https://cmlabs.co",
  "status_code": 200,
  "duration_ms": 4210,
  "metadata": {
    "title": "Professional and Reliable SEO Agency Indonesia - cmlabs",
    "meta_description": "...",
    "canonical": "https://cmlabs.co/en-id",
    "h1": ["..."],
    "h2": ["..."],
    "open_graph": { "og:title": "...", "og:image": "..." },
    "robots": "index, follow",
    "lang": "en",
    "timings": {
      "time_to_first_byte_ms": 180,
      "time_to_dom_loaded_ms": 180,
      "time_to_network_idle_ms": 2100
    }
  },
  "warnings": []
}
```

### `POST /crawl/batch`

Batch variant. Always returns `200` with an array - per-URL failures populate the `error` field of each item.

Request:

```bash
curl -X POST http://localhost:8080/crawl/batch \
  -H 'Content-Type: application/json' \
  -d '{"urls": ["https://cmlabs.co", "https://sequence.day"]}'
```

Same fields as `/crawl` except `url` → `urls` (string array). `depth`, `ignore_robots`, `timeout_ms` apply to every URL in the batch.

Response 200:

```json
[
  {
    "url": "https://cmlabs.co/en-id",
    "status_code": 200,
    "duration_ms": 4210,
    "metadata": { "...": "..." },
    "warnings": []
  },
  {
    "url": "https://sequence.day",
    "status_code": 0,
    "duration_ms": 30001,
    "error": "render timeout"
  }
]
```

### `GET /health`

```bash
curl http://localhost:8080/health
```

Response 200:

```json
{ "status": "ok", "browser": "connected" }
```

Response 503 (if Chromium process has died):

```json
{ "status": "degraded", "browser": "disconnected" }
```

---

## Error responses

Errors use a consistent envelope:

```json
{ "error": "blocked by robots.txt", "code": "blocked_by_robots" }
```

| HTTP | `code` | When |
|---|---|---|
| 400 | `missing_url` / `missing_urls` / `invalid_depth` / `invalid_json` / `invalid_body` / `invalid_url` | bad request input |
| 403 | `blocked_by_robots` | `robots.txt` disallows this path |
| 502 | `render_failed` | DNS / connection error during rendering |
| 503 | `browser_unavailable` | Chromium process died |
| 504 | `render_timeout` | page load / network exceeded timeout |
| 413 | `response_too_large` | response body exceeds size limit |
| 415 | `unsupported_content` | content type not supported |
| 500 | `internal_error` | unexpected |

## Warnings

Non-fatal issues are returned alongside a successful response in `warnings[]`:

| Value | Meaning |
|---|---|
| `networkidle_timeout` | page never reached network idle within 10s - snapshot taken anyway |
| `canonical_mismatch` | `<link rel="canonical">` points to a different URL than the final crawled URL |
| `metadata_extraction_failed` | goquery failed to parse metadata from the rendered HTML |
| `links_extraction_failed` | goquery failed to extract links from the rendered HTML |
| `storage_failed:<msg>` | HTML/JSON sidecar could not be written to `OUTPUT_DIR` |
