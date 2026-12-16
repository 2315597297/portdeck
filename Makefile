.PHONY: ui build test fmt vet cross clean

BIN ?= portdeck
VERSION ?= 0.2.0

# Build the React frontend into Go's embedded asset directory.
ui:
	cd ui && npm install && npm run build:embed

# Build a standalone zero-CGO binary for the host OS.
build: ui
	CGO_ENABLED=0 go build -trimpath -ldflags="-X main.version=$(VERSION)" -o $(BIN) ./cmd/portdeck

# Check Go formatting across cmd/ and internal/.
fmt:
	@unformatted=$$(gofmt -l cmd internal); \
	if [ -n "$$unformatted" ]; then \
		echo "Unformatted files:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

# Run go vet.
vet:
	go vet ./...

# Run backend tests and frontend type-check.
test:
	go vet ./...
	go test -v -count=1 ./...
	cd ui && npx tsc --noEmit

# Cross-compile zero-CGO release binaries into dist/.
cross: ui
	mkdir -p dist
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-X main.version=$(VERSION)" -o dist/portdeck-windows-amd64.exe ./cmd/portdeck
	CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -trimpath -ldflags="-X main.version=$(VERSION)" -o dist/portdeck-darwin-arm64 ./cmd/portdeck
	CGO_ENABLED=0 GOOS=darwin  GOARCH=amd64 go build -trimpath -ldflags="-X main.version=$(VERSION)" -o dist/portdeck-darwin-amd64 ./cmd/portdeck
	CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -trimpath -ldflags="-X main.version=$(VERSION)" -o dist/portdeck-linux-amd64 ./cmd/portdeck
	CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 go build -trimpath -ldflags="-X main.version=$(VERSION)" -o dist/portdeck-linux-arm64 ./cmd/portdeck

# Remove local build outputs.
clean:
	rm -rf dist portdeck portdeck.exe ui/dist
