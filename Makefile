.PHONY: help up down logs build run test clean

# Default target
help:
	@echo "OLAP Gateway Makefile"
	@echo ""
	@echo "Usage:"
	@echo "  make up        - Start Elasticsearch and Doris (simple mode)"
	@echo "  make up-full   - Start Elasticsearch and Doris (full mode)"
	@echo "  make down      - Stop all services"
	@echo "  make logs      - View service logs"
	@echo "  make build     - Build the application"
	@echo "  make run       - Run the application"
	@echo "  make clean     - Clean up data volumes"

# Start services (simple mode)
up:
	docker-compose -f docker-compose-simple.yml up -d
	@echo ""
	@echo "Services starting..."
	@echo "Elasticsearch: http://localhost:9200"
	@echo "Doris Web UI: http://localhost:8030"
	@echo "Doris MySQL: localhost:9030"
	@echo ""
	@echo "Wait 30-60 seconds for services to fully start, then run:"
	@echo "  make health"

# Start services (full mode)
up-full:
	docker-compose -f docker-compose.yml up -d
	@echo ""
	@echo "Services starting..."
	@echo "Elasticsearch: http://localhost:9200"
	@echo "Doris FE Web UI: http://localhost:8030"
	@echo "Doris MySQL: localhost:9030"

# Stop services
down:
	docker-compose -f docker-compose-simple.yml down 2>/dev/null || true
	docker-compose -f docker-compose.yml down 2>/dev/null || true

# View logs
logs:
	docker-compose -f docker-compose-simple.yml logs -f

# Check service health
health:
	@echo "Checking Elasticsearch..."
	@curl -s http://localhost:9200/_cluster/health | python3 -m json.tool 2>/dev/null || curl http://localhost:9200/_cluster/health
	@echo ""
	@echo "Checking Doris FE..."
	@curl -s http://localhost:8030/api/bootstrap || echo "Doris FE not ready yet"

# Build application
build:
	go build -o bin/olap-gateway ./cmd/server

# Run application
run:
	go run ./cmd/server/main.go

# Clean up volumes
clean:
	docker-compose -f docker-compose-simple.yml down -v 2>/dev/null || true
	docker-compose -f docker-compose.yml down -v 2>/dev/null || true
	rm -rf bin/
