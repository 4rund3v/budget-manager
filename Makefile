.PHONY: check test lint generate web-lint web-test web-build

check: ## Run lint and tests side by side
	$(MAKE) -j4 lint test web-lint web-test

test:
	scripts/test-db.sh go test -race -cover -coverpkg=./cmd/...,./internal/domain,./internal/postgres,./internal/service,./internal/httpapi ./...

lint:
	bin/golangci-lint run ./...

web-lint:
	cd web && npx tsc --noEmit && npm run -s lint

web-test:
	cd web && npm run -s test

web-build:
	cd web && npm run -s build

generate: ## Rebuild database models from the migrations
	scripts/test-db.sh scripts/generate-models.sh
