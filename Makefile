# Dirs
DIR_WEB_BIN=./bin/web
DIR_WEB_CMD=./cmd/wasm
DIR_WEB_FILE_PLUS=./pkg/adapters/output/web
DIR_TERMINAL_BIN=./bin/terminal
DIR_TERMINAL_CMD=./cmd/terminal

# Files
FILE_WEB_BIN=squash.wasm
FILE_WEB_INDEX=index.html
FILE_WEB_JS=wasm_exec.js
FILE_TERMINAL_BIN=squash-terminal

# Tools deployment
TOOL_TINYGO_ROOT=$(shell tinygo env TINYGOROOT)
TOOL_WASM_EXEC=$(TOOL_TINYGO_ROOT)/targets/$(FILE_WEB_JS)

# Tools developer
TOOL_GOTEST=go test
TOOL_MOCKERY=GOTOOLCHAIN=$(shell go env GOVERSION) go run github.com/vektra/mockery/v2@v2.53.8

# Docker - WEB
WEB_DOCKER_IMAGE=squash-game-web
WEB_DOCKER_TAG=latest
WEB_DOCKER_PORT=8080
WEB_DOCKERFILE=./docker/web/Dockerfile

# Docker - Terminal
TERMINAL_DOCKER_IMAGE=squash-game-terminal
TERMINAL_DOCKER_TAG=latest
TERMINAL_DOCKERFILE=./docker/terminal/Dockerfile

# Args terminal version
ARGS_TERMINAL =

.PHONY: web-deploy-local web-build web-copy-files web-serve-local-start web-clean terminal-build terminal-run terminal-clean go-mock go-test go-test-wasm go-test-all docker-web-build docker-web-run docker-web-stop docker-web-deploy docker-web-clean docker-terminal-build docker-terminal-run docker-terminal-deploy docker-terminal-stop docker-terminal-clean go-coverage docker-web-compare go-test-status go-test-create-missing

help: ## Display this help message
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# WEB VERSION
web-deploy-local: web-copy-files web-build web-serve-local-start ## Build and server web version locally

web-copy-files: ## Copy necessary files for build version web
	@echo "Copying wasm_exec.js..."
	cp $(TOOL_WASM_EXEC) $(DIR_WEB_BIN)
	cp $(DIR_WEB_CMD)/$(FILE_WEB_INDEX) $(DIR_WEB_BIN)

web-build: web-copy-files ## Compile version web
	@echo "Compiling Squash to Wasm..."
	tinygo build -o $(DIR_WEB_BIN)/$(FILE_WEB_BIN) -target wasm $(DIR_WEB_CMD)

web-serve-local-start: ## Start Go server to serve web build
	@echo "Starting Go server local..."
	go run server.go

web-clean: ## Clean web build
	rm -f $(DIR_WEB_BIN)/$(FILE_WEB_BIN)
	rm -f $(DIR_WEB_BIN)/$(FILE_WEB_JS)
	rm -f $(DIR_WEB_BIN)/$(FILE_WEB_INDEX)

# TERMINAL VERSION
terminal-build: ## Build terminal version
	@echo "Building terminal version..."
	@mkdir -p $(DIR_TERMINAL_BIN)
	go build -tags terminal -o $(DIR_TERMINAL_BIN)/$(FILE_TERMINAL_BIN) $(DIR_TERMINAL_CMD)

terminal-run: terminal-build ## Run terminal version
	@echo "Running terminal version..."
	$(DIR_TERMINAL_BIN)/$(FILE_TERMINAL_BIN) $(ARGS_TERMINAL)

terminal-clean: ## Clean terminal build
	@echo "Cleaning terminal build..."
	rm -f $(DIR_TERMINAL_BIN)/$(FILE_TERMINAL_BIN)

# DOCKER TARGETS
docker-web-build: ## Build Docker image
	@echo "Building Docker image web version..."
	docker build -f $(WEB_DOCKERFILE) -t $(WEB_DOCKER_IMAGE):$(WEB_DOCKER_TAG) .

docker-web-run: ## Run Docker container
	@echo "Running Docker container web version..."
	docker run -d --name squash-container -p $(WEB_DOCKER_PORT):$(WEB_DOCKER_PORT) $(WEB_DOCKER_IMAGE):$(WEB_DOCKER_TAG)
	@echo "Access: http://localhost:$(WEB_DOCKER_PORT)"

docker-web-stop: ## Stop Docker container
	@echo "Stopping Docker container web version..."
	docker stop squash-container || true
	docker rm squash-container || true

docker-web-deploy: docker-web-stop docker-web-build docker-web-run ## Deploy Docker container

docker-web-clean: docker-web-stop ## Clean Docker image
	@echo "Removing Docker image web version..."
	docker rmi $(WEB_DOCKER_IMAGE):$(WEB_DOCKER_TAG) || true

docker-web-compare: ## Compare Docker image sizes (with/without UPX)
	@echo "=== Building WITHOUT UPX ==="
	@docker build -f docker/web/Dockerfile.no-upx -t squash-no-upx.
	@echo "\n=== Building WITH UPX ==="
	@docker build -f docker/web/Dockerfile -t squash-game-web.
	@echo "\n=== SIZE COMPARISON ==="
	@docker images | grep squash

docker-terminal-build: ## Build Docker image for terminal version
	@echo "Building Docker image for terminal version..."
	docker build -f $(TERMINAL_DOCKERFILE) -t $(TERMINAL_DOCKER_IMAGE):$(TERMINAL_DOCKER_TAG) .

docker-terminal-run: docker-terminal-build ## Run Docker container for terminal version
	@echo "Running Docker container terminal version..."
	docker run -it --rm --name squash-terminal-container $(TERMINAL_DOCKER_IMAGE):$(TERMINAL_DOCKER_TAG) $(ARGS_TERMINAL)

docker-terminal-deploy: docker-terminal-build docker-terminal-run ## Build and run terminal Docker container

docker-terminal-stop: ## Stop Docker container for terminal version
	@echo "Stopping Docker container terminal version..."
	docker stop squash-terminal-container || true
	docker rm squash-terminal-container || true

docker-terminal-clean: docker-terminal-stop ## Clean Docker image for terminal version
	@echo "Removing Docker image terminal version..."
	docker rmi $(TERMINAL_DOCKER_IMAGE):$(TERMINAL_DOCKER_TAG) || true

# GO TOOLS
go-mock: ## Generate mocks for interfaces
	@echo "Generating mocks for rendering interfaces..."
	rm -rf internal/ports/mocks/
	$(TOOL_MOCKERY) --name=Renderer --dir=./internal/ports --output=./internal/ports/mocks --case=underscore

go-test: ## Run unit tests with coverage
	@echo "Running unit tests with coverage..."
	$(TOOL_GOTEST) -v -cover ./internal/app/... ./pkg/adapters/input/web/...

go-test-wasm: ## Run WASM tests
	@echo "Running WASM tests..."
	tinygo test -target wasm ./pkg/adapters/output/web/...

go-test-all: go-test go-test-wasm ## Run all tests

go-coverage: ## Generate coverage report
	@echo "Generating coverage report..."
	@go test -v -coverprofile=coverage.out -covermode=atomic ./internal/app/... ./pkg/adapters/input/web/...
	@echo "Core business logic coverage: coverage.out"
	@go tool cover -html=coverage.out -o coverage.html
	@echo "✅ Coverage report generated: coverage.html"
