BIN := bin/chamaleon

.PHONY: lab-up lab-down build test e2e clean

lab-up:
	docker compose up -d
	@echo "Esperando VAmPI en 127.0.0.1:5000..."
	@until curl -sf http://127.0.0.1:5000/ >/dev/null 2>&1; do sleep 1; done
	@echo "Laboratorio listo."

lab-down:
	docker compose down

build:
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o $(BIN) ./cmd/audit

test:
	go vet ./... && go test -race ./...

e2e: lab-up build
	./$(BIN) --target http://127.0.0.1:5000 --module all \
	  --userA $$VAMPI_USER_A --userB $$VAMPI_USER_B \
	  --output reports/run1 --format json,html --non-interactive