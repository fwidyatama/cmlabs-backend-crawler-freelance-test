.PHONY: help run build test test-integration install-browsers crawl-all docker docker-run tidy

help:
	@echo "Targets:"
	@echo "  install-browsers  Download Chromium via playwright-go installer"
	@echo "  run               Run server (http://localhost:8080)"
	@echo "  build             Build binary to ./bin/server"
	@echo "  test              Unit tests (-race)"
	@echo "  test-integration  Unit + playwright integration tests (requires browser)"
	@echo "  crawl-all         Boot server and crawl the 5 target URLs"
	@echo "  docker            Build Docker image (tag: cmlabs-crawler)"
	@echo "  docker-run        Run Docker image with output volume mounted"

install-browsers:
	go run github.com/playwright-community/playwright-go/cmd/playwright@v0.5700.1 install chromium

run:
	go run ./cmd/server

build:
	mkdir -p bin
	go build -o bin/server ./cmd/server

test:
	go test ./... -race

test-integration:
	go test -tags=integration ./... -race

crawl-all:
	@echo "Starting server in background..."
	@(go run ./cmd/server & echo $$! > .server.pid); \
	sleep 5; \
	echo "POSTing to /crawl/batch..."; \
	curl -s -X POST http://localhost:8080/crawl/batch \
	  -H 'Content-Type: application/json' \
	  -d '{"urls":["https://cmlabs.co","https://sequence.day","https://react.dev","https://web.dev","https://emojilog.rosano.ca"]}' \
	  | tee /tmp/crawl-result.json; \
	echo; \
	kill $$(cat .server.pid) 2>/dev/null || true; \
	rm -f .server.pid

docker:
	docker build -t cmlabs-crawler .

docker-run:
	docker run --rm -p 8080:8080 -v $$PWD/output:/app/output cmlabs-crawler

tidy:
	go mod tidy
