.PHONY: build run test test-coverage clean install-frontend build-frontend dev-frontend docker-build docker-run docker-stop docker-clean dev all help

build:
	go build -o bin/server ./cmd/api

run:
	go run ./cmd/api

test:
	go test -v ./...

test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

install-frontend:
	cd frontend && npm install

build-frontend:
	cd frontend && npm run build

dev-frontend:
	cd frontend && npm run dev

docker-build:
	docker-compose build

docker-run:
	docker-compose up

docker-stop:
	docker-compose down

docker-clean:
	docker-compose down -v

dev:
	docker-compose up -d db
	until docker-compose exec db pg_isready -U admin -q; do sleep 1; done
	go run ./cmd/api

all: build build-frontend

help:
	@echo "build            Build Go binary"
	@echo "run              Run locally"
	@echo "test             Run tests"
	@echo "test-coverage    Run tests with coverage report"
	@echo "clean            Remove build artifacts"
	@echo "install-frontend Install frontend deps"
	@echo "build-frontend   Build frontend"
	@echo "dev-frontend     Frontend dev server (port 3000)"
	@echo "docker-build     Build Docker image"
	@echo "docker-run       Start with docker-compose"
	@echo "docker-stop      Stop containers"
	@echo "docker-clean     Stop containers and remove volumes"
	@echo "dev              Start db in background, run server"
	@echo "all              Build backend and frontend"
