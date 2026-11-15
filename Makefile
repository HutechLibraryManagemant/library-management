# Biến môi trường đọc từ .env (cp .env.example .env)
-include .env
export

# Database riêng cho test tích hợp (make db tạo sẵn)
TEST_DATABASE_URL ?= postgres://library:library@localhost:5432/library_test?sslmode=disable

# Không gắn thông tin VCS vào binary (tránh lỗi khi thư mục cha có VCS khác)
GOFLAGS := -buildvcs=false
export GOFLAGS

.PHONY: help setup db api web test build docker

help:
	@echo "make setup   cài thư viện Go và pnpm (web/ là monorepo Vben)"
	@echo "make db      bật PostgreSQL bằng Docker (kèm database library_test)"
	@echo "make api     chạy API Go ở :8080 (tự migrate, tạo admin đầu tiên)"
	@echo "make web     chạy giao diện Vben ở :5173 (proxy /api sang :8080)"
	@echo "make test    chạy test Go (cả test tích hợp với library_test) và test giao diện"
	@echo "make build   build giao diện, nhúng vào Go, ra file api/bin/server"
	@echo "make docker  build image và chạy cả hệ thống bằng Docker Compose"

setup:
	cd api && go mod download
	cd web && pnpm install --frozen-lockfile

db:
	docker compose up -d --wait db
	docker compose exec -T db createdb -U library library_test 2>/dev/null || true

api:
	cd api && go run ./cmd/server

web:
	cd web && pnpm dev

test:
	cd api && TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test ./...
	cd web && pnpm exec vitest run apps/web-antd

build:
	cd web && pnpm build
	find api/web/dist -mindepth 1 ! -name .gitkeep -delete
	cp -R web/apps/web-antd/dist/. api/web/dist/
	cd api && go build -o bin/server ./cmd/server

docker:
	docker compose --profile app up --build
