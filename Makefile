# =============================================================================
#  Chameleon — CLI de Auditoría Ofensiva de APIs (OWASP API Top 10 2023)
#  Makefile para Linux (GNU make) — pipeline paso a paso
#
#  Uso rápido:
#    make help   # lista de objetivos
#    make full   # pipeline completo (check → test → build → lab → scan → report)
#
#  Requisitos: Go 1.25+, Docker (laboratorio VAmPI) y curl.
#  IMPORTANTE: cada línea de receta debe comenzar con TABULADOR, no espacios.
# =============================================================================

SHELL   := /bin/bash
GO      ?= go
COMPOSE ?= docker compose

# --------------------------- Configuración ----------------------------------
BIN_DIR   := bin
TOOL      := $(BIN_DIR)/chamaleon
LABTARGET := $(BIN_DIR)/labtarget

TARGET   ?= http://127.0.0.1:5000        # scope por defecto: solo localhost
SPEC     ?= $(TARGET)/openapi.json
OUTPUT   ?= ./reportes
MODULE   ?= all                          # bola|auth|misconfig|all
FORMAT   ?= all                          # json|html|sarif|junit|all
FAIL_ON  ?= low
SEED     ?= 1
RATE     ?= 20
MAX_REQ  ?= 1000
MAX_DUR  ?= 2m
WORKERS  ?= 4
USER_A   ?= name1
USER_B   ?= name2
LAB_SECURE ?= 0                          # 1 => laboratorio embebido en modo seguro
EXTRA_ARGS ?=                            # p. ej. EXTRA_ARGS="--resume --baseline reportes/findings.json"

# R8: los secretos SOLO se pasan por variables de entorno, nunca por flags:
#   export CHAMALEON_PASSWORD_A=pass1
#   export CHAMALEON_PASSWORD_B=pass2

.DEFAULT_GOAL := help
.PHONY: help full check fmt vet lint test race e2e build cross plan lab-up \
        lab-db lab-go lab-down lab-logs diag scan report verify clean

# ============================ PIPELINE ======================================
full: check test race e2e build lab-up scan report  ## Paso 0: pipeline completo (requiere Docker)

# ------------------- Paso 1: calidad del código -----------------------------
check: fmt vet lint  ## Paso 1: formato + go vet + lint

fmt:
	@out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "[error] archivos sin gofmt:"; echo "$$out"; echo "  solución: gofmt -w ."; exit 1; fi

vet:
	$(GO) vet ./...

lint:
	@if command -v golangci-lint >/dev/null 2>&1; then golangci-lint run ./...; else echo "[info] golangci-lint no instalado; se omite (config en .golangci.yml)"; fi

# ------------------- Paso 2: pruebas ----------------------------------------
test:  ## Paso 2a: pruebas unitarias
	$(GO) test ./...

race:  ## Paso 2b: pruebas con detector de condiciones de carrera
	$(GO) test -race ./...

e2e:  ## Paso 2c: pruebas extremo a extremo (laboratorio embebido, sin Docker)
	$(GO) test ./tests/e2e/...

# ------------------- Paso 3: compilación ------------------------------------
build:  ## Paso 3: binarios estáticos para Linux (CGO desactivado)
	CGO_ENABLED=0 $(GO) build -trimpath -o $(TOOL) ./cmd/audit
	CGO_ENABLED=0 $(GO) build -trimpath -o $(LABTARGET) ./cmd/labtarget

cross:  ## Binarios multiplataforma (Linux/Windows, amd64/arm64)
	CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 $(GO) build -trimpath -o $(BIN_DIR)/chamaleon-linux-amd64       ./cmd/audit
	CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 $(GO) build -trimpath -o $(BIN_DIR)/chamaleon-linux-arm64       ./cmd/audit
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) build -trimpath -o $(BIN_DIR)/chamaleon-windows-amd64.exe ./cmd/audit
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 $(GO) build -trimpath -o $(BIN_DIR)/chamaleon-windows-arm64.exe ./cmd/audit

# ------------------- Paso 4: laboratorio VAmPI -------------------------------
lab-up:  ## Paso 4a: levanta VAmPI (solo 127.0.0.1:5000) y espera salud
	@command -v docker >/dev/null 2>&1 || { echo "[error] Docker no está instalado"; exit 1; }
	$(COMPOSE) up -d
	@echo -n "[lab] esperando a VAmPI "; \
	ok=0; \
	for i in $$(seq 1 30); do \
		if curl -fsS $(TARGET)/ >/dev/null 2>&1; then ok=1; break; fi; \
		echo -n "."; sleep 1; \
	done; echo; \
	if [ $$ok -ne 1 ]; then echo "[error] VAmPI no responde en $(TARGET)"; exit 1; fi
	@echo "[ok] VAmPI responde en $(TARGET)"

lab-db:  ## Paso 4b: crea/puebla la BD de VAmPI (DESTRUCTIVO, solo la 1ª vez)
	@if [ "$(CONFIRM)" != "si" ]; then \
		echo "[aviso] /createdb es DESTRUCTIVO: recrea la base de datos del laboratorio."; \
		echo "        Para continuar ejecuta: make lab-db CONFIRM=si"; exit 1; fi
	curl -fsS $(TARGET)/createdb
	@echo "[ok] base de datos de VAmPI lista"

lab-go: build  ## Alternativa sin Docker: laboratorio embebido (solo localhost)
	LAB_SECURE=$(LAB_SECURE) $(LABTARGET)

lab-down:  ## Apaga el laboratorio VAmPI
	$(COMPOSE) down

lab-logs:  ## Cola de logs de VAmPI
	$(COMPOSE) logs -f vampi

diag:  ## Diagnóstico rápido del laboratorio (versión Linux de diagnostico-vampi.ps1)
	@echo "=== DIAGNÓSTICO VAmPI ==="
	@if curl -fsS $(TARGET)/ >/dev/null 2>&1; then echo "[OK] VAmPI responde"; else echo "[ERROR] VAmPI no responde (docker compose up -d)"; exit 1; fi
	@code=$$(curl -s -o /dev/null -w '%{http_code}' $(TARGET)/users/v1/_debug || echo 000); \
	echo "[INFO] /users/v1/_debug respondió HTTP $$code (200 solo en modo vulnerable)"

# ------------------- Paso 5: auditoría ---------------------------------------
plan: build  ## Muestra el plan de escaneo SIN tocar la red (--dry-run)
	$(TOOL) --target $(TARGET) --module $(MODULE) --format $(FORMAT) --output $(OUTPUT) \
		--dry-run --non-interactive --i-have-authorization $(EXTRA_ARGS)

scan: build  ## Paso 5: ejecuta la auditoría (exit 1 = hallazgos sobre el umbral)
	@if [ -z "$$CHAMALEON_PASSWORD_A" ] && [ -z "$$CHAMALEON_TOKEN_A" ]; then \
		echo "[error] define CHAMALEON_PASSWORD_A o CHAMALEON_TOKEN_A en el entorno (R8)"; exit 1; fi
	@if [ "$(MODULE)" != "misconfig" ] && [ -z "$$CHAMALEON_PASSWORD_B" ] && [ -z "$$CHAMALEON_TOKEN_B" ]; then \
		echo "[error] define CHAMALEON_PASSWORD_B o CHAMALEON_TOKEN_B para el módulo $(MODULE) (R8)"; exit 1; fi
	@$(TOOL) \
		--target $(TARGET) \
		--spec $(SPEC) \
		--userA $(USER_A) --userB $(USER_B) \
		--module $(MODULE) --intrusive \
		--format $(FORMAT) --output $(OUTPUT) \
		--i-have-authorization --non-interactive \
		--fail-on $(FAIL_ON) \
		--seed $(SEED) --rate $(RATE) \
		--max-requests $(MAX_REQ) --max-duration $(MAX_DUR) \
		--workers $(WORKERS) $(EXTRA_ARGS); \
	code=$$?; \
	if [ $$code -eq 1 ]; then \
		echo "[aviso] exit 1: hallazgos por encima del umbral '$(FAIL_ON)' (esperado en laboratorio vulnerable)"; \
		if [ "$(STRICT)" = "1" ]; then exit 1; fi; \
	elif [ $$code -ne 0 ]; then exit $$code; fi

# ------------------- Paso 6: resultados --------------------------------------
report:  ## Paso 6: lista artefactos y abre report.html si hay visor
	@ls -lh $(OUTPUT) || { echo "[error] no hay artefactos en $(OUTPUT); ejecuta 'make scan'"; exit 1; }
	@if command -v xdg-open >/dev/null 2>&1 && [ -f $(OUTPUT)/report.html ]; then \
		xdg-open $(OUTPUT)/report.html >/dev/null 2>&1 || true; \
	else echo "[info] abre manualmente: $(OUTPUT)/report.html"; fi

verify:  ## Verifica la integridad de los artefactos contra manifest.sha256
	@command -v python3 >/dev/null 2>&1 || { echo "[info] python3 no disponible; verificación omitida"; exit 0; }
	@cd $(OUTPUT) && python3 -c 'import json;d=json.load(open("manifest.sha256"));print("\n".join(v+"  "+k for k,v in d.items()))' | sha256sum -c -

# ------------------- Limpieza y ayuda ----------------------------------------
clean:  ## Elimina binarios y artefactos generados
	rm -rf $(BIN_DIR) reports reportes

help:  ## Muestra esta ayuda
	@awk 'BEGIN{FS=":.*## "} /^[a-zA-Z_-]+:.*## /{printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)