FROM golang:1.25-bookworm AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/server ./cmd/server
RUN go install github.com/playwright-community/playwright-go/cmd/playwright@v0.5700.1

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    libnss3 libatk1.0-0 libatk-bridge2.0-0 libcups2 libxkbcommon0 \
    libxcomposite1 libxdamage1 libxfixes3 libxrandr2 libgbm1 \
    libpango-1.0-0 libcairo2 libasound2 libdrm2 libxshmfence1 \
    libx11-xcb1 fonts-liberation \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=builder /out/server /app/server
COPY --from=builder /go/bin/playwright /usr/local/bin/playwright
RUN playwright install chromium && mkdir -p /app/output
EXPOSE 8080
ENV OUTPUT_DIR=/app/output
CMD ["/app/server"]
