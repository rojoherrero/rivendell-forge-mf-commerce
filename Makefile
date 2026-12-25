CONTRACTS_SRC := ../rivendell-forge-docs/contracts/mfe
BADGE_SCRIPT := ../rivendell-forge-docs/scripts/update-coverage-badge.sh

.PHONY: gen-contracts vet test coverage build build-image

gen-contracts:
	mkdir -p contracts && \
	cp "$(CONTRACTS_SRC)/forge-shell-v1.d.ts" contracts/forge-shell-v1.d.ts && \
	cp "$(CONTRACTS_SRC)/twilight-forge-theme.css" contracts/twilight-forge-theme.css

vet:
	go vet ./...
	GOOS=js GOARCH=wasm go vet ./...

test:
	go test -race ./...

coverage:
	@mkdir -p coverage
	go test -race -coverpkg=./internal/... -coverprofile=coverage/coverage.out ./...
	@go tool cover -func=coverage/coverage.out
	@go tool cover -html=coverage/coverage.out -o coverage/index.html
	@test -x $(BADGE_SCRIPT) && $(BADGE_SCRIPT) README.md --from-go coverage/coverage.out || true
	@echo ""
	@echo "Coverage reports written to coverage/index.html and coverage/coverage.out"

build:
	sh ./scripts/build.sh

build-image:
	podman build --network=host -t rivendell-forge-mf-commerce:local -f Containerfile .
