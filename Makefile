.PHONY: setup dev dev-down migrate build test lint clean proto docker-build \
       docker-build-all kind-up kind-down kind-deploy kind-status kind-logs kind-test kind-test-scale seed

SERVICES := auth ingestion orchestrator transcript notification billing analytics admin tts llm-enrichment
ALL_SERVICES := auth storage-svc ingestion orchestrator preprocessing stt-engine transcript langdetect diarization translation notification streaming-stt billing analytics admin tts llm-enrichment

# ──────────────────────────────────────────────────────────
# Dev environment
# ──────────────────────────────────────────────────────────

setup:
	@./scripts/setup-dev.sh

dev:
	docker compose up -d
	@echo "Infrastructure running. Start services with: make run-auth"

dev-down:
	docker compose down

# ──────────────────────────────────────────────────────────
# Database
# ──────────────────────────────────────────────────────────

migrate:
	@for svc in $(SERVICES); do \
		echo "Migrating unifiedvoice_$$svc..."; \
		migrate -path migrations/$$svc \
			-database "postgres://unifiedvoice:dev_password@localhost:5433/unifiedvoice_$$svc?sslmode=disable" \
			up 2>/dev/null || true; \
	done

migrate-down:
	@for svc in $(SERVICES); do \
		echo "Rolling back unifiedvoice_$$svc..."; \
		migrate -path migrations/$$svc \
			-database "postgres://unifiedvoice:dev_password@localhost:5433/unifiedvoice_$$svc?sslmode=disable" \
			down 1 2>/dev/null || true; \
	done

# ──────────────────────────────────────────────────────────
# Build
# ──────────────────────────────────────────────────────────

build:
	@for svc in $(SERVICES); do \
		echo "Building $$svc..."; \
		go build -o bin/$$svc ./services/$$svc/cmd/server; \
	done
	@echo "Building storage-svc..."
	@go build -o bin/storage-svc ./services/storage-svc/cmd/server
	@echo "Building preprocessing..."
	@go build -o bin/preprocessing ./services/preprocessing/cmd/server
	@echo "Building stt-engine..."
	@go build -o bin/stt-engine ./services/stt-engine/cmd/server
	@echo "Building tts..."
	@go build -o bin/tts ./services/tts/cmd/server

# ──────────────────────────────────────────────────────────
# Run
# ──────────────────────────────────────────────────────────

run-auth:
	go run ./services/auth/cmd/server

run-storage:
	go run ./services/storage-svc/cmd/server

run-ingestion:
	go run ./services/ingestion/cmd/server

run-orchestrator:
	go run ./services/orchestrator/cmd/server

run-preprocessing:
	go run ./services/preprocessing/cmd/server

run-stt-engine:
	go run ./services/stt-engine/cmd/server

run-transcript:
	go run ./services/transcript/cmd/server

run-langdetect:
	go run ./services/langdetect/cmd/server

run-diarization:
	go run ./services/diarization/cmd/server

run-translation:
	go run ./services/translation/cmd/server

run-notification:
	go run ./services/notification/cmd/server

run-billing:
	go run ./services/billing/cmd/server

run-analytics:
	go run ./services/analytics/cmd/server

run-admin:
	go run ./services/admin/cmd/server

run-streaming-stt:
	go run ./services/streaming-stt/cmd/server

run-tts:
	go run ./services/tts/cmd/server

run-llm-enrichment:
	go run ./services/llm-enrichment/cmd/server

run-docs:
	@echo "API docs at http://localhost:8090"
	DOCS_DIR=$(CURDIR)/docs/api go run github.com/unifiedvoice/cmd/docs

# ──────────────────────────────────────────────────────────
# Test & Lint
# ──────────────────────────────────────────────────────────

test:
	go test ./pkg/... ./services/auth/... ./services/ingestion/... ./services/orchestrator/... ./services/preprocessing/... ./services/stt-engine/... ./services/transcript/... ./services/langdetect/... ./services/diarization/... ./services/translation/... ./services/notification/... ./services/streaming-stt/... ./services/billing/... ./services/analytics/... ./services/admin/... ./services/tts/... ./services/llm-enrichment/...

e2e-test:
	go test -v -count=1 -timeout 300s ./tests/e2e/...

e2e-test-kind:
	AUTH_URL=http://localhost \
	INGESTION_URL=http://localhost \
	ORCHESTRATOR_URL=http://localhost \
	TRANSCRIPT_URL=http://localhost \
	NOTIFICATION_URL=http://localhost \
	STREAMING_STT_URL=http://localhost \
	BILLING_URL=http://localhost \
	ANALYTICS_URL=http://localhost \
	ADMIN_URL=http://localhost \
	TTS_URL=http://localhost \
	PG_K8S_NAMESPACE=unifiedvoice \
	go test -v -count=1 -timeout 300s -run 'Test(Health|Auth|Full|Upload|Pipeline|Job|Transcript|Standard|Notification|Streaming|Phase2|Ingress|Billing|APIKey|Member|Analytics|Admin|TTS)' ./tests/e2e/...

e2e-phase2:
	go test -v -count=1 -timeout 300s -run 'Test(Standard|FullPipelinePreset|Notification|StreamingSTT|Phase2|MultiplePipeline)' ./tests/e2e/...

e2e-scale:
	go test -v -count=1 -timeout 600s -run TestScale ./tests/e2e/...

e2e-scale-kind:
	AUTH_URL=http://localhost \
	INGESTION_URL=http://localhost \
	ORCHESTRATOR_URL=http://localhost \
	TRANSCRIPT_URL=http://localhost \
	NOTIFICATION_URL=http://localhost \
	STREAMING_STT_URL=http://localhost \
	go test -v -count=1 -timeout 600s -run TestScale ./tests/e2e/...

lint:
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run ./pkg/... ./services/auth/...; \
	else \
		echo "golangci-lint not installed. Install: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi

# ──────────────────────────────────────────────────────────
# Protobuf
# ──────────────────────────────────────────────────────────

proto:
	protoc --proto_path=proto \
		--go_out=proto/gen --go_opt=paths=source_relative \
		--go-grpc_out=proto/gen --go-grpc_opt=paths=source_relative \
		common/v1/common.proto storage/v1/storage.proto ingestion/v1/ingestion.proto \
		orchestrator/v1/orchestrator.proto events/v1/preprocessing.proto \
		stt/v1/stt.proto tts/v1/tts.proto enrichment/v1/enrichment.proto

# ──────────────────────────────────────────────────────────
# Docker
# ──────────────────────────────────────────────────────────

docker-build:
	@for svc in $(SERVICES); do \
		echo "Building Docker image for $$svc..."; \
		docker build -t unifiedvoice/$$svc:latest -f services/$$svc/Dockerfile .; \
	done

docker-build-web:
	@echo "Building Docker image for web..."
	docker build -t unifiedvoice/web:latest \
		--build-arg API_AUTH_URL=http://auth:8081 \
		--build-arg API_INGESTION_URL=http://ingestion:8082 \
		--build-arg API_ORCHESTRATOR_URL=http://orchestrator:8083 \
		--build-arg API_TRANSCRIPT_URL=http://transcript:8086 \
		--build-arg API_NOTIFICATION_URL=http://notification:8090 \
		--build-arg API_BILLING_URL=http://billing:8092 \
		--build-arg API_ANALYTICS_URL=http://analytics:8093 \
		--build-arg API_ADMIN_URL=http://admin:8094 \
		--build-arg API_TTS_URL=http://tts:8095 \
		./web

docker-build-piper:
	@echo "Building Docker image for piper..."
	docker build -t unifiedvoice/piper:latest services/piper

docker-build-all: docker-build-web docker-build-piper
	@for svc in $(ALL_SERVICES); do \
		echo "Building Docker image for $$svc..."; \
		docker build -t unifiedvoice/$$svc:latest -f services/$$svc/Dockerfile .; \
	done

# ──────────────────────────────────────────────────────────
# Kind Cluster
# ──────────────────────────────────────────────────────────

kind-up:
	@./scripts/kind-deploy.sh up

kind-down:
	@./scripts/kind-deploy.sh down

kind-deploy: docker-build-all
	@./scripts/kind-deploy.sh load-images
	@./scripts/kind-deploy.sh deploy

kind-status:
	@./scripts/kind-deploy.sh status

kind-logs:
	@./scripts/kind-deploy.sh logs $(SVC)

kind-test:
	@echo "Setting up port-forwards..."
	@pkill -f "kubectl port-forward" 2>/dev/null || true
	@sleep 1
	@kubectl port-forward svc/auth 8081:8081 -n unifiedvoice &>/dev/null &
	@kubectl port-forward svc/ingestion 8082:8082 -n unifiedvoice &>/dev/null &
	@kubectl port-forward svc/orchestrator 8083:8083 -n unifiedvoice &>/dev/null &
	@kubectl port-forward svc/preprocessing 8084:8084 -n unifiedvoice &>/dev/null &
	@kubectl port-forward svc/stt-engine 8085:8085 -n unifiedvoice &>/dev/null &
	@kubectl port-forward svc/transcript 8086:8086 -n unifiedvoice &>/dev/null &
	@kubectl port-forward svc/notification 8090:8090 -n unifiedvoice &>/dev/null &
	@kubectl port-forward svc/streaming-stt 8091:8091 -n unifiedvoice &>/dev/null &
	@kubectl port-forward svc/billing 8092:8092 -n unifiedvoice &>/dev/null &
	@kubectl port-forward svc/analytics 8093:8093 -n unifiedvoice &>/dev/null &
	@kubectl port-forward svc/admin 8094:8094 -n unifiedvoice &>/dev/null &
	@kubectl port-forward svc/tts 8095:8095 -n unifiedvoice &>/dev/null &
	@kubectl port-forward svc/llm-enrichment 8096:8096 -n unifiedvoice &>/dev/null &
	@sleep 3
	@echo "Running e2e tests on Kind cluster..."
	PG_K8S_NAMESPACE=unifiedvoice \
	go test -v -count=1 -timeout 300s \
		-run 'Test(Health|Auth|Full|Upload|Pipeline|Job|Transcript|Standard|Notification|Streaming|Phase2|Ingress|Billing|APIKey|Member|Analytics|Admin|TTS|Enrichment)' \
		./tests/e2e/... ; \
	rc=$$? ; \
	echo "Cleaning up port-forwards..." ; \
	pkill -f "kubectl port-forward" 2>/dev/null || true ; \
	exit $$rc

kind-test-scale:
	@echo "Setting up port-forwards for scale tests..."
	@pkill -f "kubectl port-forward" 2>/dev/null || true
	@sleep 1
	@kubectl port-forward svc/auth 8081:8081 -n unifiedvoice &>/dev/null &
	@kubectl port-forward svc/ingestion 8082:8082 -n unifiedvoice &>/dev/null &
	@kubectl port-forward svc/orchestrator 8083:8083 -n unifiedvoice &>/dev/null &
	@kubectl port-forward svc/transcript 8086:8086 -n unifiedvoice &>/dev/null &
	@kubectl port-forward svc/notification 8090:8090 -n unifiedvoice &>/dev/null &
	@kubectl port-forward svc/streaming-stt 8091:8091 -n unifiedvoice &>/dev/null &
	@sleep 3
	@echo "Running scale tests on Kind cluster..."
	PG_K8S_NAMESPACE=unifiedvoice \
	go test -v -count=1 -timeout 600s -run TestScale ./tests/e2e/... ; \
	rc=$$? ; \
	echo "Cleaning up port-forwards..." ; \
	pkill -f "kubectl port-forward" 2>/dev/null || true ; \
	exit $$rc

# ──────────────────────────────────────────────────────────
# Seed
# ──────────────────────────────────────────────────────────

seed:
	@./scripts/seed.sh

# ──────────────────────────────────────────────────────────
# Clean
# ──────────────────────────────────────────────────────────

clean:
	rm -rf bin/
