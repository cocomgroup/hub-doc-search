.PHONY: all db backend frontend clean

# Start everything
all: db backend

# Start PostgreSQL with pgvector
db:
	cd docker && docker-compose up -d

# Stop PostgreSQL
db-down:
	cd docker && docker-compose down

# Run backend
backend:
	cd backend && go mod tidy && go run cmd/server/main.go

# Run frontend
frontend:
	cd frontend && npm install && npm run dev

# Build backend
build-backend:
	cd backend && go build -o bin/server cmd/server/main.go

# Clean up
clean:
	cd docker && docker-compose down -v
	rm -rf backend/bin
	rm -rf frontend/node_modules frontend/.svelte-kit

# View logs
logs:
	cd docker && docker-compose logs -f