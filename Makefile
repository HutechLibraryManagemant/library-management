# Biến môi trường đọc từ .env (cp .env.example .env)
-include .env
export

# Không gắn thông tin VCS vào binary (tránh lỗi khi thư mục cha có VCS khác)
GOFLAGS := -buildvcs=false
export GOFLAGS

.PHONY: help setup db api web test build docker

help:
	@echo "make setup   cài thư viện Go và npm"
	@echo "make db      bật PostgreSQL bằng Docker"
	@echo "make api     chạy API Go ở :8080 (tự migrate, tạo admin đầu tiên)"
	@echo "make web     chạy Vue ở :5173 (proxy /api sang :8080)"
	@echo "make test    chạy test Go và Vue"
	@echo "make build   build Vue, nhúng vào Go, ra file api/bin/server"
	@echo "make docker  build image và chạy cả hệ thống bằng Docker Compose"

setup:
	cd api && go mod download
	cd web && npm ci

db:
	docker compose up -d db

api:
	cd api && go run ./cmd/server

web:
	cd web && npm run dev

test:
	cd api && go test ./...
	cd web && npm test

build:
	cd web && npm run build
	find api/web/dist -mindepth 1 ! -name .gitkeep -delete
	cp -R web/dist/. api/web/dist/
	cd api && go build -o bin/server ./cmd/server

docker:
	docker compose --profile app up --build
