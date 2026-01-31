# Unified Makefile for multi-stage Docker builds

# Default target
.PHONY: help
help:
	@echo "Local builds:"
	@echo "  run-arm64      - Build and run on macOS ARM64"
	@echo ""
	@echo "Docker builds (unified Dockerfile):"
	@echo "  docker-builder - Full build environment (2.85GB)"
	@echo "  docker-dev     - Development with compilation (~800MB)"
	@echo "  docker-final   - Minimal production runtime (465MB)"
	@echo "  docker-prod    - Run minimal in production mode"
	@echo ""
	@echo "Build stages:"
	@echo "  build-all      - Build all Docker stages"
	@echo "  test-all       - Test all stages"
	@echo "  clean          - Clean all build artifacts"

# Docker stage targets
.PHONY: docker-builder
docker-builder:
	@echo "Building and running builder stage (full environment)..."
	docker-compose run --rm valhalla-go

.PHONY: docker-dev
docker-dev:
	@echo "Starting development environment..."
	docker-compose run --rm valhalla-go-dev

.PHONY: docker-final
docker-final:
	@echo "Running minimal production runtime..."
	docker-compose run --rm valhalla-go-final

.PHONY: docker-prod
docker-prod:
	@echo "Running in production mode..."
	docker-compose up valhalla-go-prod

# Build all stages
.PHONY: build-all
build-all:
	@echo "Building all Docker stages..."
	docker-compose build valhalla-go
	docker-compose build valhalla-go-dev
	docker-compose build valhalla-go-final

# Show image sizes
.PHONY: sizes
sizes:
	@echo "Image size comparison:"
	@docker images | grep valhalla-go | head -5

# Clean up
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	go clean -cache
	docker-compose down
	docker system prune -f --volumes 2>/dev/null || true
