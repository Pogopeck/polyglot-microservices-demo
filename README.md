# polyglot-microservices-demo

.PHONY: build run down logs test health clean

# Build services
build:
	docker compose build

# Start services in background
run:
	docker compose up -d

# Stop services
down:
	docker compose down

# View logs
logs:
	docker compose logs -f

# Quick health check
health:
	@echo "🔍 Checking health endpoints..."
	@curl -sf http://localhost:8080/health && echo "✅ Go Auth: OK" || echo "❌ Go Auth: DOWN"
	@curl -sf http://localhost:8000/health && echo "✅ Python AI: OK" || echo "❌ Python AI: DOWN"

# End-to-end test flow
test:
	@echo "🧪 Running end-to-end test..."
	@TOKEN=$$(curl -s -X POST http://localhost:8080/login -d '{"username":"alice","password":"password123"}' | jq -r .token) && \
	if [ "$$TOKEN" != "null" ]; then \
		echo "🔑 Got token: $${TOKEN:0:20}..."; \
		curl -s -X POST http://localhost:8000/analyze \
			-H "Authorization: $$TOKEN" \
			-d '{"query":"Test query"}' | jq .; \
	else \
		echo "❌ Login failed"; \
		exit 1; \
	fi

# Clean everything
clean:
	docker compose down -v
	rm -f go-auth-service/main