.PHONY: test build test-api test-web build-api build-web \
	start-fe start-be start-all stop-fe stop-be stop-all status

RUN_DIR := .run
FE_PID := $(RUN_DIR)/fe.pid
BE_PID := $(RUN_DIR)/be.pid
FE_LOG := $(RUN_DIR)/fe.log
BE_LOG := $(RUN_DIR)/be.log
BE_HEALTH := http://127.0.0.1:24657/healthz
BE_BIN := $(RUN_DIR)/be-server

ensure-run-dir:
	@mkdir -p $(RUN_DIR)

test: test-api test-web

test-api:
	cd apps/api && go test ./...

test-web:
	cd apps/web && npm run test

build: build-api build-web

build-api:
	cd apps/api && go build ./...

build-web:
	cd apps/web && npm run build

start-fe: ensure-run-dir
	@if [ -f "$(FE_PID)" ] && kill -0 "$$(cat $(FE_PID))" 2>/dev/null; then \
		echo "frontend already running (pid=$$(cat $(FE_PID)))"; \
	else \
		echo "starting frontend..."; \
		nohup sh -c 'cd apps/web && exec npm run dev -- --host 0.0.0.0' >"$(FE_LOG)" 2>&1 & \
		echo $$! >"$(FE_PID)"; \
		echo "frontend started (pid=$$(cat $(FE_PID)))"; \
		echo "log: $(FE_LOG)"; \
	fi

start-be: ensure-run-dir
	@if [ -f "$(BE_PID)" ] && kill -0 "$$(cat $(BE_PID))" 2>/dev/null; then \
		echo "backend already running (pid=$$(cat $(BE_PID)))"; \
	else \
		echo "starting backend..."; \
		ROOT=$$(pwd); \
		( cd apps/api && env GOCACHE="$$ROOT/.run/go-build" GOMODCACHE="$$ROOT/.run/go-mod" go build -o "$$ROOT/$(BE_BIN)" ./cmd/server ) || exit 1; \
		nohup "$(BE_BIN)" >"$(BE_LOG)" 2>&1 & \
		echo $$! >"$(BE_PID)"; \
		i=1; \
		while [ $$i -le 60 ]; do \
			if curl -fsS "$(BE_HEALTH)" >/dev/null 2>&1; then \
				echo "backend ready (pid=$$(cat $(BE_PID)))"; \
				echo "log: $(BE_LOG)"; \
				exit 0; \
			fi; \
			sleep 1; \
			i=$$((i+1)); \
		done; \
		echo "backend start timeout, check log: $(BE_LOG)"; \
		exit 1; \
	fi

start-all: start-be start-fe
	@echo "frontend: http://localhost:5173"
	@echo "backend : http://localhost:24657"

stop-fe:
	@if [ -f "$(FE_PID)" ] && kill -0 "$$(cat $(FE_PID))" 2>/dev/null; then \
		echo "stopping frontend (pid=$$(cat $(FE_PID)))..."; \
		kill "$$(cat $(FE_PID))"; \
		rm -f "$(FE_PID)"; \
		echo "frontend stopped"; \
	else \
		rm -f "$(FE_PID)"; \
		echo "frontend not running"; \
	fi

stop-be:
	@if [ -f "$(BE_PID)" ] && kill -0 "$$(cat $(BE_PID))" 2>/dev/null; then \
		echo "stopping backend (pid=$$(cat $(BE_PID)))..."; \
		kill "$$(cat $(BE_PID))"; \
		rm -f "$(BE_PID)"; \
		echo "backend stopped"; \
	else \
		rm -f "$(BE_PID)"; \
		echo "backend not running"; \
	fi

stop-all: stop-fe stop-be

status:
	@echo "== process status =="
	@if [ -f "$(FE_PID)" ] && kill -0 "$$(cat $(FE_PID))" 2>/dev/null; then \
		echo "frontend: running (pid=$$(cat $(FE_PID)))"; \
	else \
		echo "frontend: stopped"; \
	fi
	@if [ -f "$(BE_PID)" ] && kill -0 "$$(cat $(BE_PID))" 2>/dev/null; then \
		if curl -fsS "$(BE_HEALTH)" >/dev/null 2>&1; then \
			echo "backend : running+ready (pid=$$(cat $(BE_PID)))"; \
		else \
			echo "backend : running but not ready (pid=$$(cat $(BE_PID)))"; \
		fi; \
	else \
		echo "backend : stopped"; \
	fi
