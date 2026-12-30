# Lệnh tắt cho các việc thường làm. Chạy: make <tên>, ví dụ: make test
# (Trên Windows dùng Git Bash hoặc chạy trực tiếp lệnh bên dưới.)

TEST_DB_ENV = TGTG_TEST_DB_OWNER_USER=$${TGTG_TEST_DB_OWNER_USER:-admin} TGTG_TEST_DB_OWNER_PASSWORD=$${TGTG_TEST_DB_OWNER_PASSWORD:-Admin@123}

.PHONY: help dev-backend dev-frontend test test-backend test-frontend lint fmt build-frontend build-windows

help:
	@echo "make dev-backend    - chạy backend (cổng 8080)"
	@echo "make dev-frontend   - chạy frontend dev (cổng 5173)"
	@echo "make test           - chạy toàn bộ test"
	@echo "make lint           - kiểm tra code (go vet, gofmt, oxlint, tsc)"
	@echo "make fmt            - định dạng code Go"
	@echo "make build-windows  - đóng gói bản chạy Windows (dist/*.zip)"

dev-backend:
	cd backend && go run ./cmd/server

dev-frontend:
	cd frontend && npm run dev

test: test-backend test-frontend

test-backend:
	cd backend && $(TEST_DB_ENV) go test -count=1 ./...

test-frontend:
	cd frontend && npm test

lint:
	cd backend && go vet ./... && test -z "$$(gofmt -l .)" || (echo "Chạy 'make fmt' để định dạng:"; gofmt -l .; exit 1)
	cd frontend && npm run lint && npm run typecheck

fmt:
	cd backend && gofmt -w .

build-frontend:
	cd frontend && npm run build

build-windows:
	./scripts/build-windows.sh
