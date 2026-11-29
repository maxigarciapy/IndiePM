.PHONY: dev dev-server dev-web web-build build test

# Run Go server and Vite dev server together (Ctrl+C stops both)
dev:
	$(MAKE) -j2 dev-server dev-web

dev-server:
	go run ./cmd/server

dev-web:
	cd web && npm run dev

web-build:
	cd web && npm run build
	touch web/dist/.gitkeep

# Production-style binary with the frontend embedded
build: web-build
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/studiohub ./cmd/server

test:
	go vet ./...
	go test ./...
