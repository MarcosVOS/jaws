.DEFAULT_GOAL := help

help:
	@grep -hE '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

.PHONY: build
build: ## Compiles the binary into ./bin
	go build -o bin/jaws ./cmd/jaws

.PHONY: test
test: ## Run the tests
	go test -v ./...

.PHONY: tidy
tidy: ## Synchronizes go.mod
	go mod tidy

.PHONY: clean
clean: ## Remove build artifacts
	rm -rf bin/ dist/