# 📦 Repository Context: Chameleon-Ciberseguridad-Ofensiva

| Metric | Value |
| :--- | :--- |
| **Repository** | `Chameleon-Ciberseguridad-Ofensiva` |
| **Files Included** | 56 |
| **Estimated Tokens** | ~62,801 tokens |
| **Lines of Code** | 7,297 lines |
| **Generated At** | 2026-12-05T17:35:29.900Z |

## 📁 Directory Structure

```text
Chameleon-Ciberseguridad-Ofensiva/
├── .git/
│   ├── hooks/
│   │   ├── applypatch-msg.sample
│   │   ├── commit-msg.sample
│   │   ├── fsmonitor-watchman.sample
│   │   ├── post-update.sample
│   │   ├── pre-applypatch.sample
│   │   ├── pre-commit.sample
│   │   ├── pre-merge-commit.sample
│   │   ├── pre-push.sample
│   │   ├── pre-rebase.sample
│   │   ├── pre-receive.sample
│   │   ├── prepare-commit-msg.sample
│   │   ├── push-to-checkout.sample
│   │   ├── sendemail-validate.sample
│   │   └── update.sample
│   ├── info/
│   │   └── exclude
│   ├── logs/
│   │   ├── refs/
│   │   │   ├── heads/
│   │   │   │   ├── func-wizard
│   │   │   │   └── main
│   │   │   └── remotes/
│   │   │       └── origin/
│   │   │           ├── func-wizard
│   │   │           └── HEAD
│   │   └── HEAD
│   ├── objects/
│   │   ├── 01/
│   │   │   └── 9b978a76db3738f43d43e87ea02ccdab458580
│   │   ├── 04/
│   │   │   └── c79f2800385bb624a01161699b87353fc8f44e
│   │   ├── 1a/
│   │   │   └── 484c121efb91dd9becaa77b5b6dcf33c9c5ba1
│   │   ├── 23/
│   │   │   └── 6ea1e167023878bc46d99d5b3bba225e39ee66
│   │   ├── 2f/
│   │   │   └── 3554a4c80f380b7dac3f7be787f51616ffb8a5
│   │   ├── 3a/
│   │   │   └── 3dd88769a443fea7a8bf266a6937a44ff9047b
│   │   ├── 4c/
│   │   │   └── c5726c1c16400d392c4d869206cb45310db4e6
│   │   ├── 53/
│   │   │   └── 47c9316ab4d4eed71eec71e6ebeda782078335
│   │   ├── 5c/
│   │   │   └── 471a2b2af86701f8c9fc14874ba1514ffa4a64
│   │   ├── 5e/
│   │   │   └── c51e051d7a8fb10a9ffd97dfd717c54871f6fb
│   │   ├── 5f/
│   │   │   └── b719204db14c073f4dec760457ca71eb0b9617
│   │   ├── 6f/
│   │   │   └── aa93607677fe124a9dc67a6d4feb0bafcf464b
│   │   ├── 7c/
│   │   │   └── 371be36e56cebe326dc426ba7f33438a87805b
│   │   ├── be/
│   │   │   ├── 748000d65a16ad40d1b797ca00eb0b03c078af
│   │   │   └── 795b147d3cfa5d43bfc4d0294720aa78ef44f2
│   │   ├── c3/
│   │   │   └── 8ec66244de78ab27d883aebb1ca3fe8cbf179b
│   │   ├── e3/
│   │   │   └── e7b7e5e10acc1731f80f7bdc3595e960848eee
│   │   ├── e8/
│   │   │   └── 9e04967f3d009e68ad2357c0d725c80a9e2315
│   │   └── pack/
│   │       ├── pack-4f82b50791d2af458b70ca544a3bdb7dce771d0f.idx
│   │       ├── pack-4f82b50791d2af458b70ca544a3bdb7dce771d0f.pack
│   │       └── pack-4f82b50791d2af458b70ca544a3bdb7dce771d0f.rev
│   ├── refs/
│   │   ├── heads/
│   │   │   ├── func-wizard
│   │   │   └── main
│   │   └── remotes/
│   │       └── origin/
│   │           ├── func-wizard
│   │           └── HEAD
│   ├── COMMIT_EDITMSG
│   ├── config
│   ├── description
│   ├── HEAD
│   ├── index
│   └── packed-refs
├── .github/
│   └── workflows/
│       └── ci.yml
├── .idea/
│   ├── .gitignore
│   ├── Chameleon-Ciberseguridad-Ofensiva.iml
│   ├── go.imports.xml
│   ├── golinter.xml
│   ├── modules.xml
│   ├── vcs.xml
│   └── workspace.xml
├── bin/
│   └── chameleon.exe
├── cmd/
│   ├── audit/
│   │   ├── main_test.go
│   │   └── main.go
│   └── labtarget/
│       └── main.go
├── docs/
│   ├── _pdf_images/
│   │   ├── img_000.jpg
│   │   ├── img_001.jpg
│   │   ├── img_002.jpg
│   │   ├── img_003.jpg
│   │   ├── img_004.jpg
│   │   ├── img_005.jpg
│   │   ├── img_006.jpg
│   │   └── img_007.jpg
│   └── _anteproyecto_raw.txt
├── internal/
│   ├── checks/
│   │   ├── auth.go
│   │   ├── bola.go
│   │   ├── check_test.go
│   │   ├── http.go
│   │   ├── misconfig.go
│   │   ├── suite.go
│   │   └── vampi_test.go
│   ├── config/
│   │   └── identities.go
│   ├── core/
│   │   ├── contracts.go
│   │   └── types.go
│   ├── discovery/
│   │   ├── discovery_test.go
│   │   ├── discovery.go
│   │   └── vampi_test.go
│   ├── engine/
│   │   ├── runner_test.go
│   │   └── runner.go
│   ├── evidence/
│   │   ├── redact_test.go
│   │   ├── redact.go
│   │   └── sink.go
│   ├── jwt/
│   │   ├── jwt_test.go
│   │   └── jwt.go
│   ├── labtarget/
│   │   └── server.go
│   ├── metrics/
│   │   ├── metrics_test.go
│   │   └── metrics.go
│   ├── remediation/
│   │   ├── dedupe.go
│   │   ├── generator_dedup_test.go
│   │   ├── generator_test.go
│   │   ├── generator.go
│   │   └── kb.json
│   ├── report/
│   │   ├── report_test.go
│   │   └── report.go
│   ├── safeguards/
│   │   ├── banner.go
│   │   ├── scope_test.go
│   │   └── scope.go
│   ├── transport/
│   │   ├── breaker_test.go
│   │   ├── breaker.go
│   │   ├── client_test.go
│   │   ├── client.go
│   │   └── limiter.go
│   └── wizard/
│       ├── art.go
│       ├── color_other.go
│       ├── color_windows.go
│       ├── secret_linux.go
│       ├── secret_other.go
│       ├── secret_windows.go
│       ├── wizard_test.go
│       └── wizard.go
├── reportes/
│   ├── checkpoint.json
│   ├── findings.json
│   ├── findings.ndjson
│   ├── manifest.sha256
│   ├── report.html
│   ├── report.junit.xml
│   └── report.sarif
├── tests/
│   └── e2e/
│       └── e2e_test.go
├── .gitignore
├── .golangci.yml
├── Anteproyecto - Ciberseguridad Ofensiva - Simón Manjoud, Ángel Godón, Gerhard Castro, Axander Chavarri.pdf
├── diagnostico-vampi.ps1
├── docker-compose.yml
├── go.mod
├── Makefile
├── Observaciones.txt
└── README.md
```

## 📄 Source Code Files

### `.gitignore`
*Language: `text` | Tokens: ~78 | Lines: 25*

```text
# IDE / editores
.idea/
.vscode/
*.iml

# Binarios compilados
bin/
*.exe
*.test
*.out

# Temporales de IDE / sistema operativo
*.swp
*.swo
*~
.DS_Store
Thumbs.db

# Logs temporales
*.log

# Artefactos de escaneo (pueden contener datos sensibles)
reportes/
reportes-vampi/
```

---

### `.golangci.yml`
*Language: `yaml` | Tokens: ~154 | Lines: 17*

```yaml
version: "2"

linters:
  default: none
  enable:
    - govet        # equivalente a go vet (ya pasa en local)
    - ineffassign  # asignaciones inútiles
    - staticcheck  # análisis estático de corrección
    - unused       # código muerto no exportado
  settings:
    staticcheck:
      checks:
        - SA*      # solo reglas de corrección, no estilo

# Nota: errcheck queda pendiente a propósito. Los caminos críticos descartan
# errores explícitamente (_ = ...); activarlo requiere repasar Close/Write en
# helpers y tests. Se documenta en docs/assumptions.md.
```

---

### `diagnostico-vampi.ps1`
*Language: `powershell` | Tokens: ~554 | Lines: 44*

```powershell
# diagnostico-vampi.ps1
$base = "http://127.0.0.1:5000"

Write-Host "`n=== DIAGNÓSTICO VAmPI ===" -ForegroundColor Cyan

# 1. Verificar que el contenedor responde
try {
    $r = Invoke-WebRequest -Uri "$base/" -Method GET -UseBasicParsing -TimeoutSec 5
    Write-Host "[OK] VAmPI responde: $($r.StatusCode)" -ForegroundColor Green
} catch {
    Write-Host "[ERROR] VAmPI no responde: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "Ejecuta: docker compose up -d" -ForegroundColor Yellow
    exit 1
}

# 2. Verificar endpoint _debug (solo funciona en modo vulnerable)
try {
    $r = Invoke-WebRequest -Uri "$base/users/v1/_debug" -Method GET -UseBasicParsing -TimeoutSec 5
    Write-Host "[OK] /users/v1/_debug responde: $($r.StatusCode)" -ForegroundColor Green
    Write-Host "     Contenido: $($r.Content.Substring(0, [Math]::Min(100, $r.Content.Length)))..." -ForegroundColor Gray
} catch {
    Write-Host "[INFO] /users/v1/_debug devolvió: $($_.Exception.Response.StatusCode.value__)" -ForegroundColor Yellow
}

# 3. Verificar registro de usuario (PUT /users/v1/{username})
Write-Host "`n=== PROBANDO REGISTRO ===" -ForegroundColor Cyan
$testUser = "diag_$(Get-Random -Maximum 9999)"
$body = @{ password = "diagpass123"; email = "diag@test.com" } | ConvertTo-Json -Compress

try {
    $r = Invoke-WebRequest -Uri "$base/users/v1/$testUser" -Method PUT -Body $body -ContentType "application/json" -UseBasicParsing -TimeoutSec 5
    Write-Host "[OK] Usuario '$testUser' creado: $($r.StatusCode)" -ForegroundColor Green
    Write-Host "     Respuesta: $($r.Content)" -ForegroundColor Gray
} catch {
    $statusCode = $_.Exception.Response.StatusCode.value__
    Write-Host "[INFO] Registro devolvió: $statusCode" -ForegroundColor Yellow
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        $errBody = $reader.ReadToEnd()
        Write-Host "     Cuerpo: $errBody" -ForegroundColor Gray
    }
}

Write-Host "`n=== DIAGNÓSTICO COMPLETADO ===" -ForegroundColor Cyan
```

---

### `docker-compose.yml`
*Language: `yaml` | Tokens: ~197 | Lines: 18*

```yaml
services:
  vampi:
    # Imagen fijada por digest (anteproyecto §3.7) para builds reproducibles.
    # Digest obtenido el 2026-12-01 con:
    #   docker inspect --format='{{index .RepoDigests 0}}' erev0s/vampi:latest
    # Para actualizar: ejecutar el comando anterior y reemplazar el digest.
    image: erev0s/vampi@sha256:0a5a224b6e14ae7da6a6ea265178ff71286ff903aec74adee98f660bb0e4ca12
    container_name: vampi_lab
    environment:
      - vulnerable=1
    ports:
      - "127.0.0.1:5000:5000"   # SOLO localhost (§2)
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "python", "-c", "import urllib.request; urllib.request.urlopen('http://localhost:5000/')"]
      interval: 5s
      timeout: 3s
      retries: 5
```

---

### `go.mod`
*Language: `text` | Tokens: ~14 | Lines: 4*

```text
module github.com/chamaleon/audit-tool

go 1.25.0
```

---

### `Makefile`
*Language: `text` | Tokens: ~198 | Lines: 29*

```text
.PHONY: build test race vet cross lab e2e clean

build:
	CGO_ENABLED=0 go build -o bin/chamaleon ./cmd/audit
	CGO_ENABLED=0 go build -o bin/labtarget ./cmd/labtarget

test:
	go test ./...

race:
	go test -race ./...

vet:
	go vet ./...

cross:
	CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -o bin/chamaleon-linux-amd64   ./cmd/audit
	CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 go build -o bin/chamaleon-linux-arm64   ./cmd/audit
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o bin/chamaleon-windows-amd64.exe ./cmd/audit
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -o bin/chamaleon-windows-arm64.exe ./cmd/audit

lab:
	go run ./cmd/labtarget

e2e:
	go test ./tests/e2e/...

clean:
	rm -rf bin reports reportes
```

---

### `Observaciones.txt`
*Language: `text` | Tokens: ~510 | Lines: 9*

```text
Observaciones:



Entre el objetivo de “Detectar las tres vulnerabilidades seleccionadas a partir del análisis de esas diferencias, asignando a cada hallazgo un nivel de severidad y de confianza” y el objetivo de “Generar automáticamente, por cada vulnerabilidad confirmada, una propuesta de mitigación y una regla de detección que sirva de apoyo a la defensa”, no se observa el correspondiente a la explotación de las vulnerabilidades seleccionadas. Por ejemplo, para confirmar una vulnerabilidad de SQL Injection, se envían ataques controlados (payloads) basados en las reglas o queries de SQL Injection para analizar cómo responde la aplicación (buscando errores de base de datos, comportamientos booleanos o retrasos de tiempo), para exponer la vulnerabilidad se suele inyectar vectores específicos y observar si la respuesta del servidor cambia.

Respecto a las tácticas y técnicas seleccionadas: T1083 es una técnica de post-compromiso en un host (ejecutar dir, ls o find dentro de un sistema ya comprometido), descubrir rutas web como /swagger o /.env desde el exterior mediante peticiones HTTP corresponde a T1595.003 (Wordlist Scanning) bajo Reconnaissance, no a T1083. T1589 se refiere a recolección pasiva/OSINT previa al ataque (buscar correos, nombres o credenciales filtradas de empleados), extraer IDs de objetos (user_id, order_id) directamente de las respuestas JSON de la API durante una prueba activa no es T1589. Si la API filtra secretos en respuestas HTTP (como mensajes de error detallados, cabeceras o JSON de depuración), no es T1552.001, ya que esta sub-técnica se refiere a leer archivos locales en disco. Solo aplicaría si la mala configuración permite descargar directamente archivos de configuración (ej. un .env expuesto).

Faltan detalles técnicos respecto al generador de contramedidas, los cual es un valor agregado al proyecto, pero no se logra identificar en el texto como se va a implementar.
```

---

### `README.md`
*Language: `markdown` | Tokens: ~1,328 | Lines: 112*

````markdown
# Chameleon

> Auditor de seguridad de APIs por línea de comandos — OWASP API Security Top 10 (2023).
> Proyecto académico de **Ciberseguridad Ofensiva** — UCAB - Grupo 3.

Chameleon adopta **varias identidades a la vez** contra una API de laboratorio y
**compara las respuestas** para delatar fallos de autorización, autenticación y
configuración. De esa comparación (el *motor diferencial*) deduce tres
vulnerabilidades del OWASP API Security Top 10 (2023) y, por cada hallazgo,
propone su mitigación y una regla de detección.

## Vulnerabilidades cubiertas
- **API1:2023 — Broken Object Level Authorization (BOLA)** - CWE-639
- **API2:2023 — Broken Authentication** (JWT) - CWE-347 / CWE-287
- **API8:2023 — Security Misconfiguration** - CWE-16 / CWE-942

## Principio de diseño
Un único **motor diferencial**: la misma petición se lanza como `anónimo`,
`usuario A`, `usuario B` y `token falsificado`; la celda anómala de la matriz
`endpoint x identidad` es la evidencia del fallo.

## Stack
- **Go (solo biblioteca estándar).** Sin librerías externas, sin código heredado
  y sin llamadas a otras herramientas (requisito del enunciado). HTTP con
  `net/http`, JWT con `crypto/*` + `encoding/base64`, concurrencia con
  `goroutines`/`sync`/`context`, CLI con `flag`, reportes con `encoding/json`
  y `html/template`, integridad de evidencia con `crypto/sha256`.
- Resultado: un **binario estático único**.

## Puesta en marcha

Requisitos: Go 1.25.0+ y Docker (para VAmPI).

```bash
# 1) Laboratorio VAmPI, accesible SOLO desde localhost
docker compose up -d

# 2) La primera vez, VAmPI necesita crear y poblar su base de datos.
#    /createdb es destructivo, por eso la herramienta no lo ejecuta.
curl http://127.0.0.1:5000/createdb
```

Usuarios por defecto de VAmPI: `name1/pass1`, `name2/pass2`, `admin/pass1`.

```bash
# 3) Compilar
make build

# 4) Ejecutar. Los secretos van SOLO por variables de entorno.
export CHAMALEON_PASSWORD_A=pass1
export CHAMALEON_PASSWORD_B=pass2

./bin/chamaleon \
  --target http://127.0.0.1:5000 \
  --spec http://127.0.0.1:5000/openapi.json \
  --userA name1 --userB name2 \
  --module all --intrusive \
  --format all --output ./reportes \
  --i-have-authorization --non-interactive \
  --fail-on low
```

- `--userA`/`--userB` reciben **solo el nombre**; las contraseñas se leen de
  `CHAMALEON_PASSWORD_A/B` (o se pueden usar `CHAMALEON_TOKEN_A/B`).
- `--intrusive` es obligatorio para BOLA y autenticación. Sin ese flag,
  `--module all` solo ejecuta `misconfig`.
- `--non-interactive` evita el prompt del banner; en CI es obligatorio junto con
  `--i-have-authorization`.
- `--format` acepta `json`, `html`, `sarif`, `junit` o `all`.
- El scope por defecto solo permite `127.0.0.1`, `localhost` y `::1`.
- Salida: `findings.json`, `findings.ndjson`, `report.html`, `report.sarif`,
  `report.junit.xml`, `manifest.sha256` y `checkpoint.json`.

Otros flags útiles: `--fail-on` (`low|medium|high|critical|none`), `--baseline`
(compara con un `findings.json` anterior), `--resume` (retoma desde checkpoint),
`--dry-run` (muestra el plan sin red) y `--max-requests`/`--max-duration`.

## Verificación rápida

Tras una ejecución completa se genera el directorio de salida (`./reportes` por
defecto) con:

| Archivo | Contenido |
| --- | --- |
| `report.html` | Reporte legible en el navegador: resumen por severidad, matriz `endpoint x identidad` y evidencia de cada hallazgo. Ábrelo con `start reportes/report.html` (Windows) o `xdg-open reportes/report.html` (Linux). |
| `findings.json` | Hallazgos estructurados (OWASP, severidad, evidencia, remediación); ideal para `jq` o integraciones. |
| `findings.ndjson` | Los mismos hallazgos, uno por línea (streaming). |
| `report.sarif` | Formato SARIF para GitHub Code Scanning u otras herramientas. |
| `report.junit.xml` | Resultados en formato JUnit para pipelines de CI. |
| `manifest.sha256` | Hashes de integridad de la evidencia. |
| `checkpoint.json` | Estado de progreso para reanudar con `--resume`. |

Cómo interpretarlos:
- **`report.html`**: vista para humanos. Empieza por el resumen de severidades y
  revisa cada tarjeta de hallazgo (petición, identidad usada y por qué la
  respuesta es anómala).
- **`findings.json`**: fuente para máquinas. Cada elemento trae `check_id`,
  `owasp`, `severity`, `evidence` y `remediation`. Un `exit code 1` en CI indica
  que se superó el umbral definido en `--fail-on`.

> Si al ejecutar aparece `flag provided but not defined: -intrusive`, estás
> usando un binario compilado viejo: vuelve a construirlo con `make build` (o
> `go build -o bin/chamaleon ./cmd/audit`) antes de repetir el escaneo.

## Ética y uso responsable
Esta herramienta es **exclusivamente académica** y se ejecuta **solo contra
objetivos autorizados de laboratorio** (`127.0.0.1`, subred del laboratorio o
dominio de prueba declarado).

## Equipo (Grupo 3)
Simón Manjoud, Ángel Godón, Axander Chavarri y Gerhard Castro.
````

---

### `tests/e2e/e2e_test.go`
*Language: `go` | Tokens: ~892 | Lines: 104*

```go
package e2e

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/engine"
	"github.com/chamaleon/audit-tool/internal/evidence"
	"github.com/chamaleon/audit-tool/internal/labtarget"
)

func runScan(t *testing.T, vulnerable bool, failOn string) (string, []core.Finding, int) {
	t.Helper()
	srv := httptest.NewServer(labtarget.NewMux(vulnerable))
	defer srv.Close()
	t.Setenv("CHAMALEON_PASSWORD_A", "pass_a")
	t.Setenv("CHAMALEON_PASSWORD_B", "pass_b")
	dir := t.TempDir()
	code, err := engine.Run(context.Background(), engine.Options{
		Target: srv.URL, Module: "all", Output: dir, Format: "all",
		UserA: "user_a", UserB: "user_b", Seed: 7, Intrusive: true,
		FailOn: failOn, MaxRequests: 500, RateRPS: 1000, Acceptance: time.Now(),
	})
	if err != nil {
		t.Fatalf("engine.Run: %v", err)
	}
	fs, err := evidence.ReadFindings(filepath.Join(dir, "findings.ndjson"))
	if err != nil {
		t.Fatal(err)
	}
	return dir, fs, code
}

func has(fs []core.Finding, checkID, variant string) bool {
	for _, f := range fs {
		if f.CheckID == checkID && f.Variant == variant {
			return true
		}
	}
	return false
}

// RF-07: las TRES vulnerabilidades detectadas y evidenciadas en el laboratorio.
func TestE2EVulnerableThreeFindings(t *testing.T) {
	dir, fs, code := runScan(t, true, "low")
	if !has(fs, "bola", "") || !has(fs, "auth", "alg-none") || !has(fs, "misconfig", "debug-json") {
		t.Fatalf("faltan hallazgos API1/API2/API8: %+v", fs)
	}
	if code != 1 {
		t.Fatalf("exit esperado 1, got %d", code)
	}
	for _, name := range []string{"findings.json", "report.html", "report.sarif", "report.junit.xml", "manifest.sha256", "checkpoint.json"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("falta artefacto %s", name)
		}
	}
	// Manifest verificable (R10).
	b, _ := os.ReadFile(filepath.Join(dir, "manifest.sha256"))
	var entries map[string]string
	if err := json.Unmarshal(b, &entries); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "findings.ndjson"))
	sum := sha256.Sum256(data)
	if entries["findings.ndjson"] != hex.EncodeToString(sum[:]) {
		t.Fatal("manifest no verifica el NDJSON")
	}
}

// Contraste: modo seguro ⇒ sin API1/API2/debug/.env; fail-on high ⇒ exit 0.
func TestE2ESecureModeNoHigh(t *testing.T) {
	_, fs, code := runScan(t, false, "high")
	if has(fs, "bola", "") || has(fs, "auth", "alg-none") || has(fs, "misconfig", "debug-json") || has(fs, "misconfig", "env-file") {
		t.Fatal("el modo seguro no debe producir hallazgos de explotación")
	}
	if code != 0 {
		t.Fatalf("exit esperado 0, got %d", code)
	}
}

// R8: nada de secretos en la evidencia persistida.
func TestE2ERedaction(t *testing.T) {
	dir, _, _ := runScan(t, true, "low")
	b, _ := os.ReadFile(filepath.Join(dir, "findings.json"))
	raw := string(b)
	for _, leak := range []string{"pass_a", "pass_b", "SECRET_B_BOOKB", "Bearer eyJ", "probe-wrong-password", "labpass", "labsecret"} {
		if strings.Contains(raw, leak) {
			t.Fatalf("fuga de secreto %q en evidencia", leak)
		}
	}
	if !strings.Contains(raw, "[REDACTED]") {
		t.Fatal("la redacción debe estar presente")
	}
}
```

---

### `internal/wizard/art.go`
*Language: `go` | Tokens: ~479 | Lines: 51*

```go
package wizard

import (
	"fmt"
	"io"
	"os"
)

// chameleonArt: camaleón ASCII de "pils" (ascii.co.uk/art/chameleon).
// Solo ASCII imprimible, ancho <= 47 columnas: se renderiza bien en cualquier
// CMD/PowerShell sin cambiar la página de códigos. Se conserva la firma.
const chameleonArt = `                      _       _._
               _,,-''' ''-,_ }'._''.,_.=._
            ,-'      _ _    '        (  @)'-,
          ,'  _..==;;::_::'-     __..----'''}
         :  .'::_;==''       ,'',: : : '' '}
        }  '::-'            /   },: : : :_,'
       :  :'     _..,,_    '., '._-,,,--\'    _
      :  ;   .-'       :      '-, ';,__\.\_.-'
     {   '  :    _,,,   :__,,--::',,}___}^}_.-'
     }        _,'__''',  ;_.-''_.-'
    :      ,':-''  ';, ;  ;_..-'
_.-' }    ,',' ,''',  : ^^
_.-''{    { ; ; ,', '  :
      }   } :  ;_,' ;  }
       {   ',',___,'   '
        ',           ,'
          '-,,__,,-'
`

// wordmarkArt: "CHAMELEON" en estilo FIGlet standard (66 columnas, ASCII puro).
const wordmarkArt = `  ____  _   _     _     __  __  _____  _      _____   ___   _   _
 / ___|| | | |   / \   |  \/  || ____|| |    | ____| / _ \ | \ | |
| |    | |_| |  / _ \  | |\/| ||  _|  | |    |  _|  | | | ||  \| |
| |___ |  _  | / ___ \ | |  | || |___ | |___ | |___ | |_| || |\  |
 \____||_| |_|/_/   \_\|_|  |_||_____||_____||_____| \___/ |_| \_|
`

const tagline = "Chameleon — Asistente de Auditoría Ofensiva"

// PrintLogo: dibujo + wordmark + subtítulo, TODO en verde si la consola lo
// soporta; en buffers/tests o consolas sin ANSI queda en texto plano (fail-safe).
func PrintLogo(out io.Writer) {
	art := chameleonArt + "\n" + wordmarkArt + "\n" + tagline + "\n\n"
	if f, ok := out.(*os.File); ok && isTTY(f) && enableANSI(f) {
		fmt.Fprint(out, "\x1b[92m"+art+"\x1b[0m")
		return
	}
	fmt.Fprint(out, art)
}
```

---

### `internal/wizard/color_other.go`
*Language: `go` | Tokens: ~43 | Lines: 9*

```go
//go:build !windows

package wizard

import "os"

// Linux/macOS: las terminales entienden ANSI de forma nativa.
func enableANSI(*os.File) bool { return true }
```

---

### `internal/wizard/color_windows.go`
*Language: `go` | Tokens: ~154 | Lines: 25*

```go
//go:build windows

package wizard

import (
	"os"
	"unsafe"
)

const enableVirtualTerminalProcessing = 0x0004

// enableANSI activa las secuencias ANSI en la consola de Windows.
// Si la consola no las soporta, devuelve false => logo en texto plano
// (nunca se imprimen códigos de escape "basura").
func enableANSI(f *os.File) bool {
	h := uintptr(f.Fd())
	var mode uint32
	ok, _, _ := procGetConsoleMode.Call(h, uintptr(unsafe.Pointer(&mode)))
	if ok == 0 {
		return false
	}
	ok, _, _ = procSetConsoleMode.Call(h, uintptr(mode|enableVirtualTerminalProcessing))
	return ok != 0
}
```

---

### `internal/wizard/wizard.go`
*Language: `go` | Tokens: ~2,649 | Lines: 324*

```go
// Package wizard implementa el asistente interactivo (paso a paso).
// Es una capa de UI sobre engine.Options: no duplica escaneo, scope ni
// secretos. Preserva R8 (secretos solo en el entorno del proceso, sin eco),
// R9 (solo TTY; fail-closed ante EOF) y §2 (scope antes de red; banner con
// marca de tiempo). Los prompts van a stderr: stdout sigue siendo de datos.
package wizard

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/chamaleon/audit-tool/internal/engine"
	"github.com/chamaleon/audit-tool/internal/safeguards"
	"github.com/chamaleon/audit-tool/internal/transport"
)

const header = `Configura y ejecuta la auditoría sobre el laboratorio autorizado.
Los secretos se piden con entrada oculta y NO se guardan en disco.
Ctrl+C cancela en cualquier momento antes de ejecutar.
`

type wizard struct {
	in    *bufio.Reader // única fuente de lectura de stdin (evita doble buffer)
	raw   io.Reader     // para detectar si es *os.File (entrada oculta real)
	out   io.Writer
	probe func(context.Context, string) error // inyectable en tests
}

// Run ejecuta el asistente. Devuelve Options listo para engine.Run y true
// si el usuario confirmó todo; false = cancelado (sin red ni archivos).
func Run(in io.Reader, out io.Writer) (engine.Options, bool) {
	w := &wizard{in: bufio.NewReader(in), raw: in, out: out, probe: defaultProbe}
	return w.run()
}

func (w *wizard) run() (engine.Options, bool) {
	opts := engine.Options{
		Module: "all", Output: "reportes", Format: "all",
		Seed: 1, RateRPS: 20, MaxRequests: 1000, MaxDuration: 2 * time.Minute,
		Workers: 4, FailOn: "low", Intrusive: true,
	}
	PrintLogo(w.out)
	fmt.Fprint(w.out, header)

	// Paso 1: objetivo (validación local de scope, SIN tráfico al objetivo).
	target, ok := w.askTarget()
	if !ok {
		return engine.Options{}, false
	}
	opts.Target = target

	// Paso 2: banner ético (mismo texto que el modo flags).
	ts, ok := w.askBanner(target)
	if !ok {
		return engine.Options{}, false
	}
	opts.Acceptance = ts

	// Paso 3: conectividad (recién ahora hay autorización registrada).
	if err := w.probe(context.Background(), target); err != nil {
		fmt.Fprintf(w.out, "\n[aviso] El objetivo no responde: %v\n", err)
		fmt.Fprintln(w.out, "  Sugerencias: docker compose up -d  y  curl "+target+"/createdb (solo la primera vez).")
		if !w.yesNo("¿Continuar de todos modos?", false) {
			return engine.Options{}, false
		}
	} else {
		fmt.Fprintln(w.out, "[ok] El objetivo responde.")
	}

	// Paso 4: spec OpenAPI opcional.
	opts.Spec = w.ask("Ruta o URL de OpenAPI (Enter para perfil de laboratorio)", "")

	// Paso 5: módulos + modo intrusivo.
	opts.Module = w.askModule()
	if opts.Module == "misconfig" {
		opts.Intrusive = false
	} else {
		opts.Intrusive = w.yesNo("¿Habilitar pruebas intrusivas (BOLA / JWT / login)? PoC no destructivo, recomendado en laboratorio", true)
	}
	if !opts.Intrusive && (opts.Module == "bola" || opts.Module == "auth") {
		fmt.Fprintln(w.out, "[aviso] bola/auth son intrusivos; sin modo intrusivo se ejecuta solo misconfig.")
		opts.Module = "misconfig"
	}

	// Paso 6: identidades y secretos (R8: sin eco, solo entorno del proceso).
	opts.UserA = w.ask("Usuario A", "name1")
	opts.UserB = w.ask("Usuario B", "name2")
	w.askSecret("CHAMALEON_TOKEN_A", "CHAMALEON_PASSWORD_A", "Contraseña de "+opts.UserA)
	w.askSecret("CHAMALEON_TOKEN_B", "CHAMALEON_PASSWORD_B", "Contraseña de "+opts.UserB)

	if opts.Intrusive && opts.Module != "misconfig" {
		if !hasSecret("A") || (opts.Module != "auth" && !hasSecret("B")) {
			fmt.Fprintln(w.out, "[aviso] Faltan credenciales para BOLA/auth (use este asistente o variables de entorno).")
			if w.yesNo("¿Ejecutar solo misconfig (pasivo)?", true) {
				opts.Module, opts.Intrusive = "misconfig", false
			} else {
				return engine.Options{}, false
			}
		}
	}

	// Paso 7: salida.
	opts.Output = w.ask("Directorio de reportes", opts.Output)
	opts.Format = w.askFormat()

	// Paso 8: resumen + confirmación final.
	w.summary(opts)
	if !w.yesNo("¿Ejecutar la auditoría ahora?", true) {
		return engine.Options{}, false
	}
	return opts, true
}

// --- pasos ---

func (w *wizard) askTarget() (string, bool) {
	scope := safeguards.DefaultLabScope()
	for {
		raw := w.ask("Objetivo (IP/URL del laboratorio; IPv6 use [::1])", "http://127.0.0.1:5000")
		target, err := normalizeTarget(raw)
		if err == nil {
			if _, err2 := scope.ResolveAndValidate(context.Background(), target); err2 != nil {
				err = err2
			}
		}
		if err != nil {
			fmt.Fprintf(w.out, "[error] %v\n", err)
			fmt.Fprintln(w.out, "  Permitidos por defecto: 127.0.0.1, localhost, ::1. Otros destinos: modo flags con --allow-cidr/--allow-host.")
			if !w.yesNo("¿Intentar con otro objetivo?", true) {
				return "", false
			}
			continue
		}
		fmt.Fprintf(w.out, "[ok] Objetivo dentro del scope: %s\n", target)
		return target, true
	}
}

func (w *wizard) askBanner(target string) (time.Time, bool) {
	fmt.Fprint(w.out, safeguards.Banner(target))
	line, err := w.in.ReadString('\n')
	if err != nil || !strings.EqualFold(strings.TrimSpace(line), "s") {
		fmt.Fprintln(w.out, "autorización rechazada; ejecución abortada")
		return time.Time{}, false
	}
	ts := time.Now()
	fmt.Fprintf(w.out, "Aceptación registrada: %s\n", ts.Format(time.RFC3339))
	return ts, true
}

func (w *wizard) askModule() string {
	for {
		m := strings.ToLower(w.ask("Módulos (bola|auth|misconfig|all)", "all"))
		if m == "todos" {
			m = "all"
		}
		switch m {
		case "bola", "auth", "misconfig", "all":
			return m
		}
		fmt.Fprintln(w.out, "[error] módulo inválido:", m)
	}
}

func (w *wizard) askFormat() string {
	for {
		f := strings.ToLower(w.ask("Formatos (json|html|sarif|junit|all)", "all"))
		switch f {
		case "json", "html", "sarif", "junit", "all":
			return f
		}
		fmt.Fprintln(w.out, "[error] formato inválido:", f)
	}
}

// askSecret: si el secreto ya está en el entorno, se reutiliza sin preguntar.
// Si no, se pide SIN ECO y se inyecta al entorno del proceso (R8: nunca a
// flags, disco ni reportes; config.LoadIdentities lo recoge sin cambios).
func (w *wizard) askSecret(tokenEnv, passEnv, label string) {
	if os.Getenv(tokenEnv) != "" || os.Getenv(passEnv) != "" {
		fmt.Fprintf(w.out, "%s: [detectado en el entorno, se reutiliza]\n", label)
		return
	}
	fmt.Fprintf(w.out, "%s (entrada oculta; Enter para omitir): ", label)
	var s string
	if f, ok := w.raw.(*os.File); ok && isTTY(f) {
		s, _ = readSecret(f, w.in)
		fmt.Fprintln(w.out) // salto de línea tras la entrada oculta
	} else {
		s = w.line()
	}
	if s == "" {
		fmt.Fprintln(w.out, "  [omitida] No se capturó contraseña (Enter vacío).")
		return
	}
	_ = os.Setenv(passEnv, s)
	fmt.Fprintf(w.out, "  [ok] Contraseña capturada (%d caracteres; no se muestra ni se guarda).\n", len([]rune(s)))
}

func hasSecret(suffix string) bool {
	return os.Getenv("CHAMALEON_TOKEN_"+suffix) != "" || os.Getenv("CHAMALEON_PASSWORD_"+suffix) != ""
}

func (w *wizard) summary(o engine.Options) {
	spec := o.Spec
	if spec == "" {
		spec = "(perfil de laboratorio)"
	}
	fmt.Fprintln(w.out, "\n--- Resumen de la ejecución ---")
	fmt.Fprintf(w.out, "Objetivo: %s\nMódulos: %s (intrusivo=%v)\nUsuarios: %s / %s\n"+
		"Secretos: solo en memoria del proceso (R8)\nSpec: %s\nSalida: %s (%s)\n"+
		"Presupuesto: %d peticiones, %s, %.0f rps, %d workers\nUmbral (--fail-on): %s\n",
		o.Target, o.Module, o.Intrusive, o.UserA, o.UserB, spec, o.Output, o.Format,
		o.MaxRequests, o.MaxDuration, o.RateRPS, o.Workers, o.FailOn)
}

// --- helpers de entrada ---

func (w *wizard) ask(label, def string) string {
	if def != "" {
		fmt.Fprintf(w.out, "%s [%s]: ", label, def)
	} else {
		fmt.Fprintf(w.out, "%s: ", label)
	}
	if v := w.line(); v != "" {
		return v
	}
	return def
}

// yesNo: EOF = NO (fail-closed, R9). Enter = valor por defecto.
func (w *wizard) yesNo(label string, def bool) bool {
	hint := "s/N"
	if def {
		hint = "S/n"
	}
	fmt.Fprintf(w.out, "%s [%s]: ", label, hint)
	line, err := w.in.ReadString('\n')
	if err != nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "":
		return def
	case "s", "si", "sí", "y", "yes":
		return true
	default:
		return false
	}
}

func (w *wizard) line() string {
	s, _ := w.in.ReadString('\n')
	return strings.TrimSpace(s)
}

func readPlain(r *bufio.Reader) (string, error) {
	s, err := r.ReadString('\n')
	return strings.TrimSpace(s), err
}

func isTTY(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

// normalizeTarget: acepta IP desnuda y completa esquema/puerto de laboratorio.
func normalizeTarget(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("objetivo vacío")
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("URL inválida: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("esquema no permitido: %s", u.Scheme)
	}
	h := u.Hostname()
	if h == "" {
		return "", fmt.Errorf("falta el host")
	}
	if u.Port() == "" && u.Scheme == "http" && (h == "localhost" || net.ParseIP(h).IsLoopback()) {
		u.Host += ":5000" // puerto por defecto de VAmPI
	}
	u.Path, u.RawQuery, u.Fragment = "", "", ""
	return u.String(), nil
}

// defaultProbe: GET / vía el Proxy de transporte (scope y presupuesto arriba).
func defaultProbe(ctx context.Context, target string) error {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	cfg := transport.DefaultConfig(1)
	cfg.MaxRequests, cfg.MaxRetries, cfg.RateRPS, cfg.Timeout = 1, 0, 10, 5*time.Second
	c, err := transport.NewClient(ctx, target, safeguards.DefaultLabScope(), cfg)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(target, "/")+"/", nil)
	if err != nil {
		return err
	}
	resp, err := c.Do(ctx, req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return nil
}
```

---

### `internal/wizard/wizard_test.go`
*Language: `go` | Tokens: ~748 | Lines: 89*

```go
package wizard

import (
	"bufio"
	"bytes"
	"context"
	"os"
	"strings"
	"testing"
)

func scripted(t *testing.T, lines ...string) (*wizard, *bytes.Buffer) {
	t.Helper()
	for _, k := range []string{"CHAMALEON_TOKEN_A", "CHAMALEON_TOKEN_B", "CHAMALEON_PASSWORD_A", "CHAMALEON_PASSWORD_B"} {
		t.Setenv(k, "") // aísla y restaura el entorno al terminar
	}
	in := strings.NewReader(strings.Join(lines, "\n") + "\n")
	var out bytes.Buffer
	return &wizard{in: bufio.NewReader(in), raw: in, out: &out,
		probe: func(context.Context, string) error { return nil }}, &out
}

// WIZ-01: camino feliz con defaults; secretos solo al entorno, nunca a la salida.
func TestWizardHappyPath(t *testing.T) {
	w, out := scripted(t, "", "s", "", "", "", "", "", "pass1", "pass2", "", "", "")
	opts, ok := w.run()
	if !ok {
		t.Fatal("el asistente debe confirmar")
	}
	if opts.Target != "http://127.0.0.1:5000" || opts.Module != "all" || !opts.Intrusive {
		t.Fatalf("opts inesperadas: %+v", opts)
	}
	if opts.UserA != "name1" || opts.UserB != "name2" || opts.Acceptance.IsZero() {
		t.Fatalf("usuarios/aceptación incorrectos: %+v", opts)
	}
	if os.Getenv("CHAMALEON_PASSWORD_A") != "pass1" || os.Getenv("CHAMALEON_PASSWORD_B") != "pass2" {
		t.Fatal("secretos deben quedar SOLO en el entorno del proceso (R8)")
	}
	if strings.Contains(out.String(), "pass1") || strings.Contains(out.String(), "pass2") {
		t.Fatal("R8: el secreto no debe aparecer en la salida del asistente")
	}
}

// WIZ-02: banner rechazado ⇒ abortado.
func TestWizardBannerRejected(t *testing.T) {
	w, _ := scripted(t, "", "n")
	if _, ok := w.run(); ok {
		t.Fatal("rechazar el banner debe abortar")
	}
}

// WIZ-03: objetivo fuera de scope ⇒ error; sin reintento ⇒ abortado (§2).
func TestWizardOutOfScope(t *testing.T) {
	w, _ := scripted(t, "http://example.com", "n")
	if _, ok := w.run(); ok {
		t.Fatal("fuera de scope debe abortar")
	}
}

// WIZ-04: EOF en stdin ⇒ fail-closed en el banner (R9).
func TestWizardEOFFailClosed(t *testing.T) {
	in := strings.NewReader("")
	var out bytes.Buffer
	w := &wizard{in: bufio.NewReader(in), raw: in, out: &out,
		probe: func(context.Context, string) error { return nil }}
	if _, ok := w.run(); ok {
		t.Fatal("EOF debe abortar (fail-closed)")
	}
}

// WIZ-05: normalización de IP desnuda al laboratorio.
func TestNormalizeTarget(t *testing.T) {
	cases := map[string]string{
		"127.0.0.1":         "http://127.0.0.1:5000",
		"localhost:5000":    "http://localhost:5000",
		"http://localhost":  "http://localhost:5000",
		"https://localhost": "https://localhost",
	}
	for in, want := range cases {
		got, err := normalizeTarget(in)
		if err != nil || got != want {
			t.Fatalf("%q => %q (err=%v), esperado %q", in, got, err, want)
		}
	}
	if _, err := normalizeTarget("ftp://127.0.0.1"); err == nil {
		t.Fatal("esquema no http(s) debe fallar")
	}
}
```

---

### `internal/transport/breaker.go`
*Language: `go` | Tokens: ~367 | Lines: 82*

```go
package transport

import (
	"sync"
	"time"
)

type breakerState int

const (
	stateClosed breakerState = iota
	stateOpen
	stateHalfOpen
)

type Breaker struct {
	mu        sync.Mutex
	threshold int
	cooldown  time.Duration
	failures  int
	state     breakerState
	openedAt  time.Time
	probing   bool
}

func NewBreaker(threshold int, cooldown time.Duration) *Breaker {
	if threshold <= 0 {
		threshold = 5
	}
	if cooldown <= 0 {
		cooldown = 5 * time.Second
	}
	return &Breaker{threshold: threshold, cooldown: cooldown, state: stateClosed}
}

func (b *Breaker) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch b.state {
	case stateClosed:
		return true
	case stateOpen:
		if time.Since(b.openedAt) >= b.cooldown {
			b.state = stateHalfOpen
			b.probing = true
			return true
		}
		return false
	case stateHalfOpen:
		if b.probing {
			return false
		}
		b.probing = true
		return true
	}
	return false
}

func (b *Breaker) Success() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failures = 0
	b.probing = false
	b.state = stateClosed
}

func (b *Breaker) Failure() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.probing = false
	if b.state == stateHalfOpen {
		b.state = stateOpen
		b.openedAt = time.Now()
		return
	}
	b.failures++
	if b.failures >= b.threshold {
		b.state = stateOpen
		b.openedAt = time.Now()
	}
}
```

---

### `internal/transport/breaker_test.go`
*Language: `go` | Tokens: ~132 | Lines: 27*

```go
package transport

import (
	"testing"
	"time"
)

func TestBreakerOpensAndSingleProbe(t *testing.T) {
	b := NewBreaker(2, 20*time.Millisecond)
	b.Failure()
	b.Failure() // abre
	if b.Allow() {
		t.Fatal("abierto debe rechazar")
	}
	time.Sleep(25 * time.Millisecond)
	if !b.Allow() {
		t.Fatal("tras cooldown debe permitir una sonda")
	}
	if b.Allow() {
		t.Fatal("semi-abierto admite UNA sola sonda")
	}
	b.Success()
	if !b.Allow() {
		t.Fatal("tras éxito debe cerrar")
	}
}
```

---

### `internal/transport/client.go`
*Language: `go` | Tokens: ~1,997 | Lines: 294*

```go
package transport

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/chamaleon/audit-tool/internal/safeguards"
)

var ErrBudgetExceeded = errors.New("presupuesto máximo de peticiones superado")

type Config struct {
	RateRPS          float64
	Burst            int
	MaxRetries       int
	MaxResponseBytes int64
	Timeout          time.Duration
	IdleReadTimeout  time.Duration
	MaxRequests      int64
	Seed             int64
}

func DefaultConfig(seed int64) Config {
	if seed == 0 {
		seed = 1
	}
	return Config{
		RateRPS: 20, Burst: 5, MaxRetries: 2, MaxResponseBytes: 1 << 20,
		Timeout: 15 * time.Second, IdleReadTimeout: 5 * time.Second,
		MaxRequests: 1000, Seed: seed,
	}
}

type Stats struct {
	Requests       int64
	Attempts       int64
	Retries        int64
	BreakerRejects int64
}

type Client struct {
	baseURL *url.URL
	scope   *safeguards.Scope
	hc      *http.Client
	limiter *Limiter
	breaker *Breaker
	cfg     Config
	rng     *rand.Rand
	mu      sync.Mutex
	stats   Stats
}

func NewClient(ctx context.Context, target string, scope *safeguards.Scope, cfg Config) (*Client, error) {
	u, err := url.Parse(target)
	if err != nil {
		return nil, fmt.Errorf("target inválido: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("scheme no soportado: %s", u.Scheme)
	}
	pinnedIP, err := scope.ResolveAndValidate(ctx, target)
	if err != nil {
		return nil, err
	}
	baseHost := u.Hostname()
	c := &Client{
		baseURL: u, scope: scope,
		limiter: NewLimiter(cfg.RateRPS, cfg.Burst),
		breaker: NewBreaker(5, 5*time.Second),
		cfg:     cfg,
		rng:     rand.New(rand.NewSource(cfg.Seed)),
	}
	tr := &http.Transport{
		Proxy: nil,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			if host == baseHost && pinnedIP != nil {
				addr = net.JoinHostPort(pinnedIP.String(), port) // pin anti-rebinding
			}
			d := net.Dialer{Timeout: 5 * time.Second}
			return d.DialContext(ctx, network, addr)
		},
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		MaxConnsPerHost:       16,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: 10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		TLSClientConfig: &tls.Config{
			MinVersion:         tls.VersionTLS12, // verificación TLS activada por defecto (§2)
			ClientSessionCache: tls.NewLRUClientSessionCache(64),
		},
	}
	c.hc = &http.Client{Transport: tr, Timeout: cfg.Timeout, CheckRedirect: c.checkRedirect}
	return c, nil
}

func (c *Client) BaseURL() string { return c.baseURL.String() }

func (c *Client) MaxBodyBytes() int64 {
	if c.cfg.MaxResponseBytes > 0 {
		return c.cfg.MaxResponseBytes
	}
	return 1 << 20
}

func (c *Client) Stats() Stats {
	return Stats{
		Requests:       atomic.LoadInt64(&c.stats.Requests),
		Attempts:       atomic.LoadInt64(&c.stats.Attempts),
		Retries:        atomic.LoadInt64(&c.stats.Retries),
		BreakerRejects: atomic.LoadInt64(&c.stats.BreakerRejects),
	}
}

func (c *Client) checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 5 {
		return errors.New("demasiados redirects")
	}
	if req.URL.Host != c.baseURL.Host {
		return fmt.Errorf("redirect fuera del host base: %s", req.URL.Host)
	}
	if _, err := c.scope.ResolveAndValidate(req.Context(), req.URL.String()); err != nil {
		return err
	}
	return nil
}

func (c *Client) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
	if req == nil || req.URL == nil {
		return nil, errors.New("request inválido")
	}
	if req.URL.Host != c.baseURL.Host {
		return nil, fmt.Errorf("request fuera del host base: %s", req.URL.Host)
	}
	atomic.AddInt64(&c.stats.Requests, 1)
	if c.cfg.MaxRequests > 0 && atomic.LoadInt64(&c.stats.Requests) > c.cfg.MaxRequests {
		return nil, ErrBudgetExceeded
	}
	if err := c.limiter.Wait(ctx); err != nil {
		return nil, err
	}
	attempts := 1
	if isIdempotent(req.Method) {
		attempts = c.cfg.MaxRetries + 1
	}
	var resp *http.Response
	var err error
	for attempt := 0; attempt < attempts; attempt++ {
		if !c.breaker.Allow() {
			atomic.AddInt64(&c.stats.BreakerRejects, 1)
			return nil, errors.New("circuit breaker abierto")
		}
		atomic.AddInt64(&c.stats.Attempts, 1)
		resp, err = c.hc.Do(req.WithContext(ctx))
		if err == nil && resp.Body != nil {
			resp.Body = newIdleBody(resp.Body, c.cfg.IdleReadTimeout)
		}
		if err != nil {
			c.breaker.Failure()
			if !isIdempotent(req.Method) || attempt == attempts-1 {
				return nil, err
			}
			atomic.AddInt64(&c.stats.Retries, 1)
			if werr := c.wait(ctx, attempt, ""); werr != nil {
				return nil, werr
			}
			continue
		}
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable {
			if attempt < attempts-1 {
				ra := resp.Header.Get("Retry-After")
				_, _ = io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
				atomic.AddInt64(&c.stats.Retries, 1)
				if werr := c.wait(ctx, attempt, ra); werr != nil {
					return nil, werr
				}
				continue
			}
			return resp, nil
		}
		if resp.StatusCode >= 500 {
			c.breaker.Failure()
			if isIdempotent(req.Method) && attempt < attempts-1 {
				_, _ = io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
				atomic.AddInt64(&c.stats.Retries, 1)
				if werr := c.wait(ctx, attempt, ""); werr != nil {
					return nil, werr
				}
				continue
			}
			return resp, nil
		}
		c.breaker.Success()
		return resp, nil
	}
	return resp, err
}

func (c *Client) wait(ctx context.Context, attempt int, retryAfter string) error {
	wait := parseRetryAfter(retryAfter)
	if wait <= 0 {
		wait = c.backoff(attempt)
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(wait):
		return nil
	}
}

func (c *Client) backoff(attempt int) time.Duration {
	base := 200 * time.Millisecond << uint(attempt)
	if base > 5*time.Second {
		base = 5 * time.Second
	}
	c.mu.Lock()
	jitter := time.Duration(c.rng.Int63n(int64(base/2 + 1))) // jitter obligatorio (R3)
	c.mu.Unlock()
	return base/2 + jitter
}

func isIdempotent(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	return false
}

func parseRetryAfter(v string) time.Duration {
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil {
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		return time.Until(t)
	}
	return 0
}

// idleBody corta una respuesta que gotea bytes: el timer se resetea con cada
// Read productivo; si no llega nada en IdleReadTimeout, cierra el body (R4).
type idleBody struct {
	rc    io.ReadCloser
	timer *time.Timer
	idle  time.Duration
}

func newIdleBody(rc io.ReadCloser, idle time.Duration) io.ReadCloser {
	if idle <= 0 {
		return rc
	}
	b := &idleBody{rc: rc, idle: idle}
	b.timer = time.AfterFunc(idle, func() { _ = rc.Close() })
	return b
}

func (b *idleBody) Read(p []byte) (int, error) {
	n, err := b.rc.Read(p)
	if n > 0 {
		b.timer.Reset(b.idle)
	}
	if err != nil {
		b.timer.Stop()
	}
	return n, err
}

func (b *idleBody) Close() error {
	b.timer.Stop()
	return b.rc.Close()
}
```

---

### `internal/transport/client_test.go`
*Language: `go` | Tokens: ~1,128 | Lines: 147*

```go
package transport

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chamaleon/audit-tool/internal/safeguards"
)

func newClient(t *testing.T, base string, cfg Config) *Client {
	t.Helper()
	c, err := NewClient(context.Background(), base, safeguards.DefaultLabScope(), cfg)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

func TestRetryOnlyIdempotent(t *testing.T) {
	var gets, posts int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			atomic.AddInt32(&posts, 1)
		} else {
			atomic.AddInt32(&gets, 1)
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	cfg := DefaultConfig(1)
	cfg.MaxRetries = 2
	cfg.RateRPS = 1000
	c := newClient(t, srv.URL, cfg)

	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/x", nil)
	_, _ = c.Do(context.Background(), req)
	if atomic.LoadInt32(&gets) != 3 {
		t.Fatalf("GET debe reintentar 3 veces, fue %d", gets)
	}

	req, _ = http.NewRequest(http.MethodPost, srv.URL+"/x", nil)
	_, _ = c.Do(context.Background(), req)
	if atomic.LoadInt32(&posts) != 1 {
		t.Fatalf("POST NUNCA debe reintentarse, fue %d", posts)
	}
}

func TestRetryAfterSecondsRespected(t *testing.T) {
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&n, 1) == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	cfg := DefaultConfig(1)
	cfg.RateRPS = 1000
	c := newClient(t, srv.URL, cfg)
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/x", nil)
	start := time.Now()
	resp, err := c.Do(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if time.Since(start) < time.Second {
		t.Fatal("debe respetar Retry-After: 1s")
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status final %d", resp.StatusCode)
	}
}

func TestIdleReadTimeoutCutsDrip(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		fl := w.(http.Flusher)
		_, _ = w.Write([]byte("a"))
		fl.Flush()
		time.Sleep(3 * time.Second) // gotea: supera el idle de 300ms
		_, _ = w.Write([]byte("b"))
		fl.Flush()
	}))
	defer srv.Close()
	cfg := DefaultConfig(1)
	cfg.IdleReadTimeout = 300 * time.Millisecond
	cfg.Timeout = 10 * time.Second
	cfg.RateRPS = 1000
	c := newClient(t, srv.URL, cfg)
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/drip", nil)
	resp, err := c.Do(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	start := time.Now()
	_, err = io.ReadAll(resp.Body)
	if err == nil {
		t.Fatal("la respuesta que gotea debe cortarse por idle timeout")
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("el corte idle debe ocurrir pronto, no esperar al timeout total")
	}
}

func TestRedirectOutOfScopeBlocked(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://example.com/", http.StatusFound)
	}))
	defer srv.Close()
	c := newClient(t, srv.URL, DefaultConfig(1))
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/r", nil)
	if _, err := c.Do(context.Background(), req); err == nil {
		t.Fatal("redirect fuera de scope debe bloquearse")
	}
}

func TestBudgetExceeded(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	defer srv.Close()
	cfg := DefaultConfig(1)
	cfg.MaxRequests = 2
	cfg.RateRPS = 1000
	c := newClient(t, srv.URL, cfg)
	for i := 0; i < 2; i++ {
		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/x", nil)
		resp, err := c.Do(context.Background(), req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	}
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/x", nil)
	if _, err := c.Do(context.Background(), req); err != ErrBudgetExceeded {
		t.Fatalf("esperaba ErrBudgetExceeded, got %v", err)
	}
}
```

---

### `internal/transport/limiter.go`
*Language: `go` | Tokens: ~263 | Lines: 64*

```go
package transport

import (
	"context"
	"sync"
	"time"
)

type Limiter struct {
	mu     sync.Mutex
	rate   float64
	burst  float64
	tokens float64
	last   time.Time
}

func NewLimiter(rps float64, burst int) *Limiter {
	if rps <= 0 {
		rps = 0
	}
	if burst <= 0 {
		burst = 1
	}
	return &Limiter{
		rate:   rps,
		burst:  float64(burst),
		tokens: float64(burst),
		last:   time.Now(),
	}
}

func (l *Limiter) Wait(ctx context.Context) error {
	if l.rate <= 0 {
		return nil
	}

	for {
		l.mu.Lock()
		now := time.Now()
		elapsed := now.Sub(l.last).Seconds()
		l.tokens += elapsed * l.rate
		if l.tokens > l.burst {
			l.tokens = l.burst
		}
		l.last = now

		if l.tokens >= 1 {
			l.tokens--
			l.mu.Unlock()
			return nil
		}

		waitSeconds := (1 - l.tokens) / l.rate
		l.mu.Unlock()

		wait := time.Duration(waitSeconds * float64(time.Second))
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
}
```

---

### `internal/safeguards/banner.go`
*Language: `go` | Tokens: ~582 | Lines: 60*

```go
package safeguards

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"time"
)

const bannerTpl = `============================================================
 Chameleon — Auditoría Ofensiva de APIs (OWASP API Top 10)
============================================================
ADVERTENCIA LEGAL Y ÉTICA
Esta herramienta realiza pruebas de auditoría ofensiva ÚNICAMENTE
sobre objetivos con autorización explícita. Las pruebas son de solo
lectura / PoC no destructivo.
El uso contra sistemas de terceros SIN autorización puede constituir
delito conforme a la Ley Especial contra los Delitos Informáticos de
Venezuela (Gaceta Oficial N.o 37.313 del 30/10/2001; Art. 6 y Art. 7).

Objetivo autorizado de esta ejecución: %s
Modo de operación: solo lectura / confirmación diferencial

Al continuar, usted declara que:
(1) cuenta con autorización para auditar el objetivo;
(2) asume la responsabilidad legal del uso;
(3) usará los resultados con fines de defensa y mejora.
Esta aceptación quedará registrada con fecha y hora.
------------------------------------------------------------
¿Acepta estas condiciones y confirma su autorización? [s/N]: `

// ConfirmBanner: interactivo pide "s"; no interactivo es FAIL-CLOSED y exige
// declaración explícita (flag/env). Nunca auto-acepta en silencio.
func ConfirmBanner(out io.Writer, in io.Reader, target string, nonInteractive, authorized bool) (time.Time, bool) {
	fmt.Fprintf(out, bannerTpl, target)
	if nonInteractive {
		if !authorized {
			fmt.Fprintln(out, "[no-interactivo] FALTA declaración de autorización: use --i-have-authorization o CHAMALEON_AUTHORIZED=1. Abortado (fail-closed).")
			return time.Time{}, false
		}
		ts := time.Now()
		fmt.Fprintf(out, "[no-interactivo] autorización declarada explícitamente y registrada: %s\n", ts.Format(time.RFC3339))
		return ts, true
	}
	r := bufio.NewReader(in)
	line, err := r.ReadString('\n')
	if err != nil {
		return time.Time{}, false
	}
	if strings.EqualFold(strings.TrimSpace(line), "s") {
		ts := time.Now()
		fmt.Fprintf(out, "Aceptación registrada: %s\n", ts.Format(time.RFC3339))
		return ts, true
	}
	return time.Time{}, false
}

func Banner(target string) string { return fmt.Sprintf(bannerTpl, target) }
```

---

### `internal/safeguards/scope.go`
*Language: `go` | Tokens: ~960 | Lines: 126*

```go
package safeguards

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strings"
)

// Scope: allowlist estricta. Valida host Y IP resuelta, y fija (pin) la IP.
// SensitiveCIDRs NUNCA se pueden autorizar; DeniedCIDRs solo con --allow-cidr.
type Scope struct {
	AllowedHosts   map[string]bool
	AllowedCIDRs   []*net.IPNet
	DeniedCIDRs    []*net.IPNet
	SensitiveCIDRs []*net.IPNet
}

func DefaultLabScope() *Scope {
	s := &Scope{AllowedHosts: map[string]bool{"127.0.0.1": true, "localhost": true, "::1": true}}
	for _, c := range []string{"169.254.0.0/16", "fe80::/10"} {
		_, cidr, _ := net.ParseCIDR(c)
		s.SensitiveCIDRs = append(s.SensitiveCIDRs, cidr)
	}
	for _, c := range []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"} {
		_, cidr, _ := net.ParseCIDR(c)
		s.DeniedCIDRs = append(s.DeniedCIDRs, cidr)
	}
	return s
}

// AllowCIDR autoriza explícitamente un rango (queda registrado en el reporte).
func (s *Scope) AllowCIDR(cidr string) error {
	_, n, err := net.ParseCIDR(cidr)
	if err != nil {
		return fmt.Errorf("CIDR inválido %q: %w", cidr, err)
	}
	for _, sens := range s.SensitiveCIDRs {
		if sens.Contains(n.IP) || n.Contains(sens.IP) {
			return fmt.Errorf("no se puede autorizar un rango sensible: %s", cidr)
		}
	}
	s.AllowedCIDRs = append(s.AllowedCIDRs, n)
	return nil
}

func (s *Scope) ResolveAndValidate(ctx context.Context, rawURL string) (net.IP, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("url inválida: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("esquema no permitido: %s", u.Scheme)
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if !s.hostAllowed(host) {
		return nil, fmt.Errorf("host %q fuera del scope autorizado", host)
	}
	if ip := net.ParseIP(host); ip != nil { // IP literal: sin DNS, sin TOCTOU.
		if err := s.checkIP(ip); err != nil {
			return nil, err
		}
		return ip, nil
	}
	res := net.Resolver{}
	ips, err := res.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("resolución de %q: %w", host, err)
	}
	for _, ipa := range ips {
		if err := s.checkIP(ipa.IP); err == nil {
			return ipa.IP, nil
		}
	}
	return nil, fmt.Errorf("ninguna IP resuelta de %q está autorizada", host)
}

func (s *Scope) checkIP(ip net.IP) error {
	for _, c := range s.SensitiveCIDRs {
		if c.Contains(ip) {
			return fmt.Errorf("IP %s en rango sensible (metadata/link-local): bloqueada", ip)
		}
	}
	if ip.IsLoopback() { // loopback = laboratorio; el host ya pasó la allowlist.
		return nil
	}
	for _, c := range s.AllowedCIDRs {
		if c.Contains(ip) {
			return nil
		}
	}
	for _, c := range s.DeniedCIDRs {
		if c.Contains(ip) {
			return fmt.Errorf("IP %s bloqueada (RFC1918/ULA sin autorización; use --allow-cidr)", ip)
		}
	}
	return fmt.Errorf("IP %s fuera de la allowlist de laboratorio", ip)
}

func (s *Scope) hostAllowed(h string) bool {
	if s.AllowedHosts[h] {
		return true
	}
	for a := range s.AllowedHosts {
		if strings.HasPrefix(a, "*.") && strings.HasSuffix(h, a[1:]) {
			return true
		}
	}
	return false
}

// AllowHost declara un dominio de prueba autorizado. La IP resuelta aún debe
// pasar checkIP (loopback o CIDR autorizado): declarar el host no salta el scope.
func (s *Scope) AllowHost(host string) error {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		return fmt.Errorf("host vacío")
	}
	if net.ParseIP(host) != nil {
		return fmt.Errorf("para IPs use --allow-cidr: %s", host)
	}
	s.AllowedHosts[host] = true
	return nil
}
```

---

### `internal/safeguards/scope_test.go`
*Language: `go` | Tokens: ~164 | Lines: 20*

```go
package safeguards

import (
	"context"
	"testing"
)

func TestScopeBlocksOutOfScopeHost(t *testing.T) {
	s := DefaultLabScope()
	if _, err := s.ResolveAndValidate(context.Background(), "http://169.254.169.254/"); err == nil {
		t.Fatal("la IP de metadata debe estar bloqueada")
	}
	if _, err := s.ResolveAndValidate(context.Background(), "http://example.com/"); err == nil {
		t.Fatal("un host fuera del allowlist debe fallar")
	}
	if _, err := s.ResolveAndValidate(context.Background(), "http://127.0.0.1:5000/"); err != nil {
		t.Fatalf("127.0.0.1 debe estar permitido en laboratorio: %v", err)
	}
}
```

---

### `internal/report/report.go`
*Language: `go` | Tokens: ~8,272 | Lines: 755*

```go
package report

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/chamaleon/audit-tool/internal/core"
)

type Metrics struct {
	Jobs           int     `json:"jobs"`
	Findings       int     `json:"findings"`
	NewFindings    int     `json:"new_findings"`
	QueueWaitP50Ms float64 `json:"queue_wait_p50_ms"`
	QueueWaitP95Ms float64 `json:"queue_wait_p95_ms"`
	QueueWaitP99Ms float64 `json:"queue_wait_p99_ms"`
	CheckRunP50Ms  float64 `json:"check_run_p50_ms"`
	CheckRunP95Ms  float64 `json:"check_run_p95_ms"`
	CheckRunP99Ms  float64 `json:"check_run_p99_ms"`
	Requests       int64   `json:"requests"`
	Attempts       int64   `json:"attempts"`
	Retries        int64   `json:"retries"`
	BreakerRejects int64   `json:"breaker_rejects"`
}

type Meta struct {
	Tool            string    `json:"tool"`
	ToolVersion     string    `json:"tool_version"`
	RulesetVersion  string    `json:"ruleset_version"`
	RunID           string    `json:"run_id,omitempty"`
	Target          string    `json:"target"`
	StartedAt       time.Time `json:"started_at"`
	FinishedAt      time.Time `json:"finished_at"`
	AcceptanceStamp time.Time `json:"ethics_acceptance"`
	Seed            int64     `json:"seed"`
	Intrusive       bool      `json:"intrusive"`
	AllowedCIDRs    []string  `json:"allowed_cidrs,omitempty"`
	AllowedHosts    []string  `json:"allowed_hosts,omitempty"`
	Partial         bool      `json:"partial,omitempty"`
	PartialReason   string    `json:"partial_reason,omitempty"`
	GoVersion       string    `json:"go_version,omitempty"`
	Metrics         *Metrics  `json:"metrics,omitempty"`
}

type ViewData struct {
	Meta     Meta           `json:"meta"`
	Findings []core.Finding `json:"findings"`
}

// htmlData es el modelo de la vista HTML (separado de ViewData para no alterar
// el esquema JSON de findings.json).
type htmlData struct {
	Meta     Meta
	Findings []core.Finding
	Total    int
	Counts   severityCounts
}

type severityCounts struct {
	Critical int
	High     int
	Medium   int
	Low      int
	Info     int
}

// severityRank ordena la vista HTML de mayor a menor gravedad.
func severityRank(s core.Severity) int {
	switch s {
	case core.SeverityCritical:
		return 0
	case core.SeverityHigh:
		return 1
	case core.SeverityMedium:
		return 2
	case core.SeverityLow:
		return 3
	default:
		return 4
	}
}

// sortBySeverity devuelve una copia ordenada (estable) sin mutar la entrada:
// el orden original se conserva en findings.json / findings.ndjson.
func sortBySeverity(findings []core.Finding) []core.Finding {
	out := make([]core.Finding, len(findings))
	copy(out, findings)
	sort.SliceStable(out, func(i, j int) bool {
		return severityRank(out[i].Severity) < severityRank(out[j].Severity)
	})
	return out
}

func countSeverities(findings []core.Finding) severityCounts {
	var c severityCounts
	for _, f := range findings {
		switch f.Severity {
		case core.SeverityCritical:
			c.Critical++
		case core.SeverityHigh:
			c.High++
		case core.SeverityMedium:
			c.Medium++
		case core.SeverityLow:
			c.Low++
		default:
			c.Info++
		}
	}
	return c
}

// --- Enlaces de referencia (OWASP / CWE / MITRE) para badges clicables ---

var owaspAPI2023 = map[string]string{
	"API1:2023":  "https://owasp.org/API-Security/editions/2023/en/0xa1-broken-object-level-authorization/",
	"API2:2023":  "https://owasp.org/API-Security/editions/2023/en/0xa2-broken-authentication/",
	"API3:2023":  "https://owasp.org/API-Security/editions/2023/en/0xa3-broken-object-property-level-authorization/",
	"API4:2023":  "https://owasp.org/API-Security/editions/2023/en/0xa4-unrestricted-resource-consumption/",
	"API5:2023":  "https://owasp.org/API-Security/editions/2023/en/0xa5-broken-function-level-authorization/",
	"API6:2023":  "https://owasp.org/API-Security/editions/2023/en/0xa6-unrestricted-access-to-sensitive-business-flows/",
	"API7:2023":  "https://owasp.org/API-Security/editions/2023/en/0xa7-server-side-request-forgery/",
	"API8:2023":  "https://owasp.org/API-Security/editions/2023/en/0xa8-security-misconfiguration/",
	"API9:2023":  "https://owasp.org/API-Security/editions/2023/en/0xa9-improper-inventory-management/",
	"API10:2023": "https://owasp.org/API-Security/editions/2023/en/0xaa-unsafe-consumption-of-apis/",
}

// owaspURL devuelve el enlace de la categoría; si el identificador no se
// reconoce, apunta al índice del OWASP API Top 10 2023 (nunca deja href vacío).
func owaspURL(id string) string {
	if u, ok := owaspAPI2023[strings.ToUpper(strings.TrimSpace(id))]; ok {
		return u
	}
	return "https://owasp.org/API-Security/editions/2023/en/0x00-toc/"
}

// cweURL acepta "CWE-639" o "639" y devuelve la ficha de MITRE; "" si no es válido.
func cweURL(id string) string {
	n := strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(id)), "CWE-")
	if n == "" || strings.IndexFunc(n, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
		return ""
	}
	return "https://cwe.mitre.org/data/definitions/" + n + ".html"
}

// mitreURL acepta T1078 y sub-técnicas T1078.001; "" si no es válido.
func mitreURL(id string) string {
	u := strings.ToUpper(strings.TrimSpace(id))
	if !strings.HasPrefix(u, "T") || len(u) < 2 {
		return ""
	}
	parts := strings.Split(u[1:], ".")
	for _, p := range parts {
		if p == "" || strings.IndexFunc(p, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
			return ""
		}
	}
	return "https://attack.mitre.org/techniques/T" + strings.Join(parts, "/") + "/"
}

// fmtTime evita el "0001-01-01" cuando la marca de tiempo no está definida.
func fmtTime(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	return t.Format("2006-01-02 15:04:05")
}

// writeAtomic: temp + rename. En Windows os.Rename usa MOVEFILE_REPLACE_EXISTING
// (reemplaza archivos); el archivo tmp debe estar CERRADO antes del rename.
func writeAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func WriteJSON(dir string, meta Meta, findings []core.Finding) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	if findings == nil {
		findings = []core.Finding{} // 0 hallazgos => "findings": [] (no null)
	}
	b, err := json.MarshalIndent(ViewData{Meta: meta, Findings: findings}, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(dir, "findings.json"), b)
}

// htmlTpl: reporte autocontenido (CSS/JS embebidos, sin CDNs ni recursos
// externos). Contadores calculados en Go; filtros y evidencia colapsable en JS
// puro. Todo el contenido dinámico pasa por el escapado de html/template.
const htmlTpl = `<!doctype html>
<html lang="es">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Reporte de Auditoría Ofensiva — Chameleon</title>
<style>
:root{
  --bg:#f5f6f8; --surface:#fff; --ink:#111827; --muted:#6b7280; --line:#e5e7eb;
  --brand:#0f766e; --brand-soft:#ccfbf1;
  --mono:ui-monospace,SFMono-Regular,Consolas,"Liberation Mono",monospace;
  --shadow:0 1px 2px rgba(17,24,39,.06),0 8px 24px rgba(17,24,39,.05);
}
*{box-sizing:border-box}
html{-webkit-text-size-adjust:100%}
body{margin:0;background:var(--bg);color:var(--ink);font:15px/1.55 -apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,Helvetica,Arial,sans-serif}
h1,h2,h3{margin:0;line-height:1.2;letter-spacing:-.01em}
a{color:var(--brand);text-decoration:none}
a:hover{text-decoration:underline}
code,pre{font-family:var(--mono)}
.hero{background:radial-gradient(1100px 320px at 8% -30%,#115e59 0%,transparent 62%),linear-gradient(135deg,#0b3b38,#0f172a);color:#e6fffb;padding:30px 24px 24px}
.hero-inner{max-width:1180px;margin:0 auto;display:flex;flex-wrap:wrap;gap:18px;align-items:flex-end;justify-content:space-between}
.brand{font-weight:700;font-size:.78rem;letter-spacing:.16em;text-transform:uppercase;color:#5eead4}
.hero h1{font-size:1.7rem;margin-top:8px;color:#fff}
.hero .target{margin:8px 0 0;font-family:var(--mono);font-size:.86rem;color:#a7f3d0;word-break:break-all}
.chips{display:flex;flex-wrap:wrap;gap:8px;justify-content:flex-end}
.chip{background:rgba(255,255,255,.1);border:1px solid rgba(94,234,212,.25);color:#d1fae5;border-radius:999px;padding:4px 11px;font-size:.76rem;white-space:nowrap}
.chip.warn{background:#78350f;border-color:#b45309;color:#fde68a}
.wrap{max-width:1180px;margin:0 auto;padding:24px}
.summary{display:grid;grid-template-columns:repeat(auto-fit,minmax(132px,1fr));gap:12px;margin-bottom:22px}
.card{--card-color:#cbd5e1;display:block;width:100%;text-align:left;font:inherit;cursor:pointer;background:var(--surface);border:1px solid var(--line);border-left:4px solid var(--card-color);border-radius:12px;padding:13px 16px;box-shadow:var(--shadow);transition:transform .12s ease,box-shadow .12s ease}
.card:hover{transform:translateY(-1px);box-shadow:0 2px 4px rgba(17,24,39,.08),0 12px 28px rgba(17,24,39,.08)}
.card:focus-visible{outline:2px solid var(--brand);outline-offset:2px}
.card .label{display:block;font-size:.7rem;text-transform:uppercase;letter-spacing:.09em;color:var(--muted);font-weight:700}
.card .value{display:block;font-size:2rem;font-weight:700;line-height:1.15;color:var(--card-color);margin-top:2px}
.card.total{--card-color:#0f172a}
.card.critical{--card-color:#7e22ce}
.card.high{--card-color:#b91c1c}
.card.medium{--card-color:#b45309}
.card.low{--card-color:#0369a1}
.card.info{--card-color:#475569}
.meta{display:grid;grid-template-columns:repeat(auto-fit,minmax(200px,1fr));gap:12px 20px;background:var(--surface);border:1px solid var(--line);border-radius:12px;padding:16px 18px;margin:0 0 26px;box-shadow:var(--shadow)}
.meta dt{font-size:.7rem;text-transform:uppercase;letter-spacing:.08em;color:var(--muted);font-weight:700}
.meta dd{margin:2px 0 0;font-size:.9rem;word-break:break-word}
.section-head{display:flex;flex-wrap:wrap;gap:12px;align-items:center;justify-content:space-between;margin-bottom:14px}
.section-head h2{font-size:1.25rem}
.filters{display:flex;flex-wrap:wrap;gap:10px;align-items:center;position:sticky;top:8px;z-index:5;background:rgba(245,246,248,.88);backdrop-filter:blur(8px);padding:7px 10px;border:1px solid var(--line);border-radius:999px}
.filters label{display:inline-flex;align-items:center;gap:6px;font-size:.78rem;color:var(--muted)}
select{font:inherit;font-size:.82rem;padding:5px 10px;border:1px solid var(--line);border-radius:999px;background:#fff;color:var(--ink)}
select:focus-visible{outline:2px solid var(--brand);outline-offset:1px}
#visible-count{font-size:.78rem;color:var(--muted);padding-left:2px}
.table-wrap{background:var(--surface);border:1px solid var(--line);border-radius:12px;box-shadow:var(--shadow);overflow-x:auto;margin-bottom:10px}
#findings-table{width:100%;border-collapse:collapse;font-size:.82rem}
#findings-table thead th{background:#f8fafc;text-align:left;font-size:.67rem;text-transform:uppercase;letter-spacing:.07em;color:var(--muted);padding:10px 12px;border-bottom:1px solid var(--line);white-space:nowrap}
#findings-table tbody td{padding:10px 12px;border-bottom:1px solid #f1f5f9;vertical-align:top}
#findings-table tbody tr:last-child td{border-bottom:0}
#findings-table tbody tr:hover{background:#fbfcfd}
.finding-row[hidden]{display:none}
.cell-id{font-family:var(--mono);font-size:.72rem;color:var(--muted);white-space:nowrap}
.cell-summary{min-width:220px}
.cell-remediation{color:var(--muted);min-width:200px;max-width:340px}
.cell-remediation span{display:-webkit-box;-webkit-line-clamp:3;-webkit-box-orient:vertical;overflow:hidden}
.reflink{font-size:.78rem;white-space:nowrap}
.detail-title{font-size:1.1rem;margin:22px 0 12px}
.finding{--sev:#475569;--sev-bg:#f1f5f9;--sev-line:#cbd5e1;background:var(--surface);border:1px solid var(--line);border-left:4px solid var(--sev);border-radius:12px;padding:16px 18px;margin-bottom:14px;box-shadow:var(--shadow);scroll-margin-top:16px}
.finding[hidden]{display:none}
.finding.critical{--sev:#7e22ce;--sev-bg:#f3e8ff;--sev-line:#d8b4fe}
.finding.high{--sev:#b91c1c;--sev-bg:#fee2e2;--sev-line:#fca5a5}
.finding.medium{--sev:#b45309;--sev-bg:#fef3c7;--sev-line:#fcd34d}
.finding.low{--sev:#0369a1;--sev-bg:#e0f2fe;--sev-line:#7dd3fc}
.finding.info{--sev:#475569;--sev-bg:#f1f5f9;--sev-line:#cbd5e1}
.finding-head{display:flex;gap:12px;align-items:flex-start}
.finding-title{flex:1 1 auto;min-width:0}
.finding-title h3{font-size:1.02rem}
.finding-title .endpoint{display:inline-block;margin-top:7px;font-size:.8rem;color:#334155;background:#f8fafc;border:1px solid var(--line);border-radius:6px;padding:2px 8px;word-break:break-all}
.method{font-weight:700;color:#0f766e;margin-right:6px}
.finding-id{font-family:var(--mono);font-size:.74rem;color:var(--muted);white-space:nowrap}
.pill{flex:0 0 auto;display:inline-block;font-size:.7rem;font-weight:700;letter-spacing:.06em;text-transform:uppercase;padding:3px 9px;border-radius:999px;background:var(--sev-bg);color:var(--sev);border:1px solid var(--sev-line);margin-top:2px}
.tags{display:flex;flex-wrap:wrap;gap:6px;margin-top:12px}
.tag{display:inline-block;font-size:.72rem;padding:3px 8px;border-radius:6px;background:#f8fafc;border:1px solid var(--line);color:#334155;line-height:1.5}
a.tag:hover{background:#f0fdfa;border-color:#99f6e4;color:#0f766e;text-decoration:none}
.tag.owasp{background:#fff7ed;border-color:#fed7aa;color:#9a3412}
.tag.mitre{background:#eff6ff;border-color:#bfdbfe;color:#1e40af}
.tag.warn{background:#fef3c7;border-color:#fcd34d;color:#92400e}
.tag.ok{background:#dcfce7;border-color:#86efac;color:#166534}
.finding-meta{display:flex;flex-wrap:wrap;gap:6px 16px;margin-top:10px;font-size:.78rem;color:var(--muted)}
.finding-meta b{color:#334155;font-weight:600}
.remediation{margin-top:12px;background:#f8fafc;border:1px solid var(--line);border-radius:10px;padding:10px 12px}
.remediation .mini-label{font-size:.68rem;text-transform:uppercase;letter-spacing:.08em;color:var(--muted);font-weight:700}
.remediation p{margin:4px 0 0;font-size:.9rem;white-space:pre-line}
details.disclosure{margin-top:10px;border:1px solid var(--line);border-radius:10px;background:#fcfcfd;padding:0 12px}
details.disclosure>summary{list-style:none;cursor:pointer;display:flex;align-items:center;gap:8px;padding:10px 0;font-size:.84rem;font-weight:600;color:#334155}
details.disclosure>summary::-webkit-details-marker{display:none}
details.disclosure>summary::before{content:"▸";display:inline-block;color:var(--sev);transition:transform .15s ease}
details.disclosure[open]>summary::before{transform:rotate(90deg)}
details.disclosure>summary:hover{color:var(--sev)}
details.disclosure>*:not(summary){margin-bottom:12px}
pre{margin:0;padding:12px;background:#0f172a;color:#e2e8f0;border-radius:8px;font-size:.78rem;line-height:1.45;overflow:auto;white-space:pre-wrap;word-break:break-word}
.ev{border-top:1px dashed var(--line);padding-top:12px;margin-top:12px}
.ev:first-of-type{border-top:0;padding-top:0;margin-top:0}
.ev-head{display:flex;flex-wrap:wrap;gap:8px;align-items:center;margin-bottom:8px;font-size:.76rem;color:var(--muted)}
.io{display:grid;grid-template-columns:1fr 1fr;gap:10px;align-items:start}
.io-label{font-size:.66rem;text-transform:uppercase;letter-spacing:.08em;color:var(--muted);font-weight:700;margin-bottom:4px}
.hash{font-family:var(--mono);font-size:.7rem;color:#94a3b8;word-break:break-all}
.refs{margin:0;padding-left:18px;font-size:.8rem}
.refs li{margin:2px 0;word-break:break-all}
.empty{background:var(--surface);border:1px dashed var(--line);border-radius:12px;padding:30px;text-align:center;color:var(--muted)}
footer{max-width:1180px;margin:0 auto;padding:6px 24px 34px;color:#94a3b8;font-size:.76rem}
@media (max-width:860px){.io{grid-template-columns:1fr}}
@media (max-width:720px){.hero{padding:24px 14px 20px}.wrap{padding:16px 14px}.filters{position:static}}
@media print{body{background:#fff}.filters{display:none}.finding{box-shadow:none;break-inside:avoid}pre{background:#f8fafc;color:#111827;border:1px solid var(--line)}}
</style>
</head>
<body>
<header class="hero">
<div class="hero-inner">
<div>
<div class="brand">Chameleon</div>
<h1>Reporte de Auditoría Ofensiva</h1>
<p class="target">{{.Meta.Target}}</p>
</div>
<div class="chips">
<span class="chip">Ruleset {{.Meta.RulesetVersion}}</span>
<span class="chip">Semilla {{.Meta.Seed}}</span>
<span class="chip">{{.Meta.Tool}} {{.Meta.ToolVersion}}</span>
{{if .Meta.Intrusive}}<span class="chip warn">Modo intrusivo</span>{{else}}<span class="chip">Solo lectura</span>{{end}}
</div>
</div>
</header>

<main class="wrap">
<section class="summary" aria-label="Resumen por severidad">
<button type="button" class="card total" data-filter-severity=""><span class="label">Total</span><span class="value" id="count-total">{{.Total}}</span></button>
<button type="button" class="card critical" data-filter-severity="critical"><span class="label">Critical</span><span class="value" id="count-critical">{{.Counts.Critical}}</span></button>
<button type="button" class="card high" data-filter-severity="high"><span class="label">High</span><span class="value" id="count-high">{{.Counts.High}}</span></button>
<button type="button" class="card medium" data-filter-severity="medium"><span class="label">Medium</span><span class="value" id="count-medium">{{.Counts.Medium}}</span></button>
<button type="button" class="card low" data-filter-severity="low"><span class="label">Low</span><span class="value" id="count-low">{{.Counts.Low}}</span></button>
<button type="button" class="card info" data-filter-severity="info"><span class="label">Info</span><span class="value" id="count-info">{{.Counts.Info}}</span></button>
</section>

<dl class="meta">
<div><dt>Objetivo</dt><dd>{{.Meta.Target}}</dd></div>
<div><dt>Inicio</dt><dd>{{fmtTime .Meta.StartedAt}}</dd></div>
<div><dt>Fin</dt><dd>{{fmtTime .Meta.FinishedAt}}</dd></div>
<div><dt>Aceptación ética</dt><dd>{{fmtTime .Meta.AcceptanceStamp}}</dd></div>
{{if .Meta.Metrics}}
<div><dt>Jobs</dt><dd>{{.Meta.Metrics.Jobs}}</dd></div>
<div><dt>Peticiones</dt><dd>{{.Meta.Metrics.Requests}}</dd></div>
<div><dt>p95 cola</dt><dd>{{printf "%.1f ms" .Meta.Metrics.QueueWaitP95Ms}}</dd></div>
<div><dt>p95 check</dt><dd>{{printf "%.1f ms" .Meta.Metrics.CheckRunP95Ms}}</dd></div>
{{end}}
</dl>

<div class="section-head">
<h2>Resumen de hallazgos</h2>
<div class="filters" id="filters">
<label>Severidad
<select id="filter-severity">
<option value="">Todas</option>
<option value="critical">Critical</option>
<option value="high">High</option>
<option value="medium">Medium</option>
<option value="low">Low</option>
<option value="info">Info</option>
</select>
</label>
<label>Módulo
<select id="filter-module">
<option value="">Todos</option>
<option value="bola">bola</option>
<option value="auth">auth</option>
<option value="misconfig">misconfig</option>
</select>
</label>
<span id="visible-count"></span>
</div>
</div>

{{if .Findings}}
<div class="table-wrap">
<table id="findings-table">
<thead>
<tr><th>ID</th><th>Check</th><th>Variante</th><th>OWASP</th><th>MITRE</th><th>Severidad</th><th>Confianza</th><th>Resumen</th><th>Remediación</th></tr>
</thead>
<tbody>
{{range .Findings}}
{{$f := .}}
<tr class="finding-row" data-id="{{$f.ID}}" data-severity="{{$f.Severity}}" data-module="{{$f.CheckID}}">
<td><a class="cell-id" href="#finding-{{$f.ID}}">#{{$f.ID}}</a></td>
<td>{{$f.CheckID}}{{if $f.Intrusive}} <span class="tag warn">intrusivo</span>{{end}}</td>
<td>{{if $f.Variant}}{{$f.Variant}}{{else}}—{{end}}</td>
<td><a class="reflink" href="{{owaspURL $f.OWASP}}" target="_blank" rel="noopener noreferrer">{{$f.OWASP}}</a></td>
<td>{{range $f.MITRE}}{{$u := mitreURL .}}{{if $u}}<a class="reflink" href="{{$u}}" target="_blank" rel="noopener noreferrer">{{.}}</a>{{else}}<span class="reflink">{{.}}</span>{{end}} {{end}}</td>
<td><span class="pill {{$f.Severity}}">{{$f.Severity}}</span></td>
<td>{{$f.Confidence}}</td>
<td class="cell-summary">{{$f.Summary}}</td>
<td class="cell-remediation"><span title="{{$f.Remediation}}">{{$f.Remediation}}</span></td>
</tr>
{{end}}
</tbody>
</table>
</div>

<h2 class="detail-title">Detalle y evidencia</h2>
<div id="findings">
{{range .Findings}}
{{$f := .}}
<article id="finding-{{$f.ID}}" class="finding {{$f.Severity}}" data-id="{{$f.ID}}" data-severity="{{$f.Severity}}" data-module="{{$f.CheckID}}">
<div class="finding-head">
<span class="pill {{$f.Severity}}">{{$f.Severity}}</span>
<div class="finding-title">
<h3>{{$f.Summary}}</h3>
<span class="endpoint"><span class="method">{{$f.Endpoint.Method}}</span>{{$f.Endpoint.Path}}</span>
</div>
<span class="finding-id">#{{$f.ID}}</span>
</div>

<div class="tags">
<a class="tag owasp" href="{{owaspURL $f.OWASP}}" target="_blank" rel="noopener noreferrer">{{$f.OWASP}}</a>
{{range $f.CWE}}{{$u := cweURL .}}{{if $u}}<a class="tag" href="{{$u}}" target="_blank" rel="noopener noreferrer">{{.}}</a>{{else}}<span class="tag">{{.}}</span>{{end}}{{end}}
{{range $f.MITRE}}{{$u := mitreURL .}}{{if $u}}<a class="tag mitre" href="{{$u}}" target="_blank" rel="noopener noreferrer">{{.}}</a>{{else}}<span class="tag mitre">{{.}}</span>{{end}}{{end}}
{{if $f.Known}}<span class="tag ok">conocido</span>{{end}}
{{if $f.Intrusive}}<span class="tag warn">intrusivo</span>{{end}}
</div>

<div class="finding-meta">
<span><b>Check</b> {{$f.CheckID}}{{if $f.Variant}} · {{$f.Variant}}{{end}}</span>
<span><b>Confianza</b> {{$f.Confidence}}</span>
{{if $f.Resource}}<span><b>Recurso</b> {{$f.Resource}}</span>{{end}}
<span><b>Capturas</b> {{len $f.Evidence}}</span>
</div>

{{if $f.Remediation}}
<div class="remediation">
<div class="mini-label">Remediación</div>
<p>{{$f.Remediation}}</p>
</div>
{{end}}

{{if $f.Evidence}}
<details class="disclosure">
<summary>Evidencia ({{len $f.Evidence}} capturas)</summary>
{{range $f.Evidence}}
<div class="ev">
<div class="ev-head">
{{if .Label}}<span class="tag">{{.Label}}</span>{{end}}
{{if .Role}}<span>{{.Role}}</span>{{end}}
{{if .StatusCode}}<span>HTTP {{.StatusCode}}</span>{{end}}
<span class="hash">sha256 {{.BodyHash}}</span>
{{if .Truncated}}<span class="tag warn">truncado</span>{{end}}
</div>
<div class="io">
<div><div class="io-label">Request</div><pre>{{.RequestRaw}}</pre></div>
<div><div class="io-label">Response</div><pre>{{.ResponseRaw}}</pre></div>
</div>
</div>
{{end}}
</details>
{{end}}

{{if $f.DetectRule}}
<details class="disclosure">
<summary>Regla de detección ({{$f.RuleFormat}})</summary>
<pre>{{$f.DetectRule}}</pre>
</details>
{{end}}

{{if $f.References}}
<details class="disclosure">
<summary>Referencias</summary>
<ul class="refs">
{{range $f.References}}<li><a href="{{.}}" target="_blank" rel="noopener noreferrer">{{.}}</a></li>
{{end}}
</ul>
</details>
{{end}}
</article>
{{end}}
</div>
{{else}}
<p class="empty">No se registraron hallazgos.</p>
{{end}}
</main>

<footer>Generado por {{.Meta.Tool}} {{.Meta.ToolVersion}} · {{fmtTime .Meta.FinishedAt}} · Reporte autocontenido, sin recursos externos.</footer>

<script>
(function () {
  var sevSel = document.getElementById("filter-severity");
  var modSel = document.getElementById("filter-module");
  var visible = document.getElementById("visible-count");
  if (!sevSel || !modSel) { return; }
  var buckets = Array.prototype.slice.call(document.querySelectorAll(".summary [data-filter-severity]"));
  var rows = Array.prototype.slice.call(document.querySelectorAll(".finding-row"));
  var details = Array.prototype.slice.call(document.querySelectorAll(".finding"));
  function matches(el, sev, mod) {
    return (!sev || el.getAttribute("data-severity") === sev) &&
           (!mod || el.getAttribute("data-module") === mod);
  }
  function apply() {
    var sev = sevSel.value;
    var mod = modSel.value;
    var source = rows.length ? rows : details;
    var ids = {};
    source.forEach(function (el) {
      if (matches(el, sev, mod)) { ids[el.getAttribute("data-id")] = true; }
    });
    rows.forEach(function (el) { el.hidden = !ids[el.getAttribute("data-id")]; });
    details.forEach(function (el) { el.hidden = !ids[el.getAttribute("data-id")]; });
    if (visible) {
      visible.textContent = Object.keys(ids).length + " de " + source.length + " hallazgos";
    }
    buckets.forEach(function (c) {
      var target = c.getAttribute("data-filter-severity");
      c.setAttribute("aria-pressed", target === sev ? "true" : "false");
    });
  }
  buckets.forEach(function (c) {
    c.addEventListener("click", function () {
      sevSel.value = c.getAttribute("data-filter-severity");
      apply();
    });
  });
  sevSel.addEventListener("change", apply);
  modSel.addEventListener("change", apply);
  apply();
})();
</script>
</body>
</html>`

func WriteHTML(dir string, meta Meta, findings []core.Finding) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	tpl, err := template.New("report").Funcs(template.FuncMap{
		"owaspURL": owaspURL,
		"cweURL":   cweURL,
		"mitreURL": mitreURL,
		"fmtTime":  fmtTime,
	}).Parse(htmlTpl)
	if err != nil {
		return err
	}
	out := filepath.Join(dir, "report.html")
	tmp := out + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	data := htmlData{Meta: meta, Findings: sortBySeverity(findings), Total: len(findings), Counts: countSeverities(findings)}
	if data.Findings == nil {
		data.Findings = []core.Finding{} // 0 hallazgos => sección vacía, no nil
	}
	if err := tpl.Execute(f, data); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil { // cerrar ANTES del rename (Windows)
		return err
	}
	return os.Rename(tmp, out)
}

// --- SARIF 2.1.0 (structs propios, sin dependencias) ---

type sarifLog struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}
type sarifRun struct {
	Tool    sarifTool     `json:"tool"`
	Results []sarifResult `json:"results"`
}
type sarifTool struct {
	Driver sarifDriver `json:"driver"`
}
type sarifRule struct {
	ID               string       `json:"id"`
	ShortDescription sarifMessage `json:"shortDescription"`
	HelpURI          string       `json:"helpUri,omitempty"`
}
type sarifDriver struct {
	Name           string      `json:"name"`
	Version        string      `json:"version"`
	InformationURI string      `json:"informationUri"`
	Rules          []sarifRule `json:"rules,omitempty"`
}
type sarifResult struct {
	RuleID              string            `json:"ruleId"`
	Level               string            `json:"level"`
	Message             sarifMessage      `json:"message"`
	Locations           []sarifLocation   `json:"locations"`
	PartialFingerprints map[string]string `json:"partialFingerprints,omitempty"`
}
type sarifMessage struct {
	Text string `json:"text"`
}
type sarifLocation struct {
	PhysicalLocation sarifPhysical `json:"physicalLocation"`
}
type sarifPhysical struct {
	ArtifactLocation sarifArtifact `json:"artifactLocation"`
}
type sarifArtifact struct {
	URI string `json:"uri"`
}

func sarifLevel(s core.Severity) string {
	switch s {
	case core.SeverityCritical, core.SeverityHigh:
		return "error"
	case core.SeverityMedium:
		return "warning"
	default:
		return "note"
	}
}

func WriteSARIF(dir string, meta Meta, findings []core.Finding) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	log := sarifLog{
		Schema:  "https://json.schemastore.org/sarif-2.1.0.json",
		Version: "2.1.0",
		Runs: []sarifRun{{
			Tool:    sarifTool{Driver: sarifDriver{Name: meta.Tool, Version: meta.ToolVersion, InformationURI: "https://owasp.org/API-Security/editions/2023/en/0x00-toc/"}},
			Results: []sarifResult{}, // 0 hallazgos => "results": [] (no null)
		}},
	}

	rulesSeen := map[string]bool{}
	for _, f := range findings {
		ruleID := f.CheckID
		if f.Variant != "" {
			ruleID += ":" + f.Variant
		}
		if !rulesSeen[ruleID] {
			rulesSeen[ruleID] = true
			help := ""
			if len(f.References) > 0 {
				help = f.References[0]
			}
			log.Runs[0].Tool.Driver.Rules = append(log.Runs[0].Tool.Driver.Rules, sarifRule{
				ID: ruleID, ShortDescription: sarifMessage{Text: f.CheckID + " " + f.Variant}, HelpURI: help,
			})
		}
		log.Runs[0].Results = append(log.Runs[0].Results, sarifResult{
			RuleID:              ruleID,
			Level:               sarifLevel(f.Severity),
			Message:             sarifMessage{Text: f.Summary},
			Locations:           []sarifLocation{{PhysicalLocation: sarifPhysical{ArtifactLocation: sarifArtifact{URI: meta.Target + f.Endpoint.Path}}}},
			PartialFingerprints: map[string]string{"chamaleonFindingId": f.ID},
		})
	}
	b, err := json.MarshalIndent(log, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(dir, "report.sarif"), b)
}

// --- JUnit (para CI) ---

type junitSuites struct {
	XMLName  xml.Name     `xml:"testsuites"`
	Name     string       `xml:"name,attr"`
	Tests    int          `xml:"tests,attr"`
	Failures int          `xml:"failures,attr"`
	Suites   []junitSuite `xml:"testsuite"`
}
type junitSuite struct {
	Name     string      `xml:"name,attr"`
	Tests    int         `xml:"tests,attr"`
	Failures int         `xml:"failures,attr"`
	Cases    []junitCase `xml:"testcase"`
}
type junitCase struct {
	Name      string        `xml:"name,attr"`
	Classname string        `xml:"classname,attr"`
	Failure   *junitFailure `xml:"failure,omitempty"`
}
type junitFailure struct {
	Message string `xml:"message,attr"`
	Type    string `xml:"type,attr"`
	Content string `xml:",chardata"`
}

func WriteJUnit(dir string, meta Meta, findings []core.Finding) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	suite := junitSuite{Name: meta.Tool}
	failures := 0
	for _, f := range findings {
		tc := junitCase{Name: f.CheckID + ":" + f.Variant + " " + f.Endpoint.Path, Classname: f.OWASP}
		if !f.Known {
			tc.Failure = &junitFailure{Message: f.Summary, Type: string(f.Severity), Content: f.Remediation}
			failures++
		}
		suite.Cases = append(suite.Cases, tc)
	}
	if len(findings) == 0 {
		suite.Cases = append(suite.Cases, junitCase{Name: "sin-hallazgos", Classname: meta.Tool})
	}
	suite.Tests = len(suite.Cases)
	suite.Failures = failures
	doc := junitSuites{Name: meta.Tool, Tests: suite.Tests, Failures: failures, Suites: []junitSuite{suite}}
	b, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(dir, "report.junit.xml"), append([]byte(xml.Header), b...))
}

// WriteManifest registra el hash de ÚNICAMENTE los archivos indicados (los
// generados en la corrida actual), evitando arrastrar artefactos de corridas
// anteriores que puedan vivir en el mismo directorio de salida.
func WriteManifest(dir string, names ...string) error {
	manifestPath := filepath.Join(dir, "manifest.sha256")
	entries := make(map[string]string, len(names))
	for _, name := range names {
		sum, err := hashFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		entries[name] = sum
	}
	b, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(manifestPath, b)
}

// hashFile calcula el SHA-256 de un archivo cerrando el descriptor al terminar.
func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
```

---

### `internal/report/report_test.go`
*Language: `go` | Tokens: ~2,745 | Lines: 316*

```go
package report

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chamaleon/audit-tool/internal/core"
)

func sample() (Meta, []core.Finding) {
	meta := Meta{Tool: "Chamaleon", ToolVersion: "test", RulesetVersion: "2026.11.1", Target: "http://127.0.0.1:5000", StartedAt: time.Now(), FinishedAt: time.Now(), Seed: 1}
	fs := []core.Finding{{ID: "abc", CheckID: "bola", Variant: "", OWASP: "API1:2023", CWE: []string{"CWE-639"}, MITRE: []string{"T1087"}, Severity: core.SeverityHigh, Confidence: core.ConfidenceHigh, Summary: "BOLA confirmada", Endpoint: core.Endpoint{Method: "GET", Path: "/books/v1/{book_title}"}, Evidence: []core.Evidence{{Label: "attack", Role: "userA", StatusCode: 200, RequestRaw: "GET /x", ResponseRaw: "HTTP 200\n\n{}", BodyHash: "h"}}}}
	return meta, fs
}

// Regresión B-01: el template usaba {{string .Severity}} y paniqueaba al parsear.
func TestWriteHTMLNoPanic(t *testing.T) {
	dir := t.TempDir()
	meta, fs := sample()
	if err := WriteHTML(dir, meta, fs); err != nil {
		t.Fatalf("WriteHTML: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "report.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `class="pill high"`) {
		t.Fatal("la severidad debe renderizarse como clase CSS")
	}
}

// La barra de resumen debe incluir contadores por severidad y el total.
func TestWriteHTMLCounters(t *testing.T) {
	dir := t.TempDir()
	meta, fs := sample() // 1 hallazgo High
	if err := WriteHTML(dir, meta, fs); err != nil {
		t.Fatalf("WriteHTML: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "report.html"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{
		`id="count-total">1<`,
		`id="count-high">1<`,
		`id="count-critical">0<`,
		`id="filter-severity"`,
		`id="filter-module"`,
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("el reporte debe incluir %q", want)
		}
	}
}

// Con 0 hallazgos el HTML no debe fallar y debe mostrar contadores en 0.
func TestWriteHTMLZeroFindings(t *testing.T) {
	dir := t.TempDir()
	meta, _ := sample()
	if err := WriteHTML(dir, meta, nil); err != nil {
		t.Fatalf("WriteHTML con 0 hallazgos: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "report.html"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, `id="count-total">0<`) {
		t.Fatal("el total debe ser 0")
	}
	if !strings.Contains(s, "No se registraron hallazgos.") {
		t.Fatal("debe indicar que no hubo hallazgos")
	}
	if !strings.Contains(s, `id="filter-severity"`) || !strings.Contains(s, `id="filter-module"`) {
		t.Fatal("los filtros deben renderizarse aunque no haya hallazgos")
	}
}

// El contenido dinámico debe seguir escapándose (no inyección de HTML).
func TestWriteHTMLEscapesFindingContent(t *testing.T) {
	dir := t.TempDir()
	meta, fs := sample()
	fs[0].Summary = `<script>alert(1)</script>`
	if err := WriteHTML(dir, meta, fs); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "report.html"))
	if strings.Contains(string(b), `<script>alert(1)</script>`) {
		t.Fatal("el contenido de un hallazgo debe escaparse, no inyectarse")
	}
}

// La tabla de resumen (columnas originales) debe existir y compartir data-id
// con la tarjeta de detalle, para que los filtros oculten ambas a la vez.
func TestWriteHTMLSummaryTable(t *testing.T) {
	dir := t.TempDir()
	meta, fs := sample()
	if err := WriteHTML(dir, meta, fs); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "report.html"))
	s := string(b)
	if !strings.Contains(s, `<table id="findings-table">`) {
		t.Fatal("debe existir la tabla de resumen")
	}
	for _, h := range []string{
		"<th>ID</th>", "<th>Check</th>", "<th>Variante</th>", "<th>OWASP</th>",
		"<th>MITRE</th>", "<th>Severidad</th>", "<th>Confianza</th>",
		"<th>Resumen</th>", "<th>Remediación</th>",
	} {
		if !strings.Contains(s, h) {
			t.Fatalf("la tabla de resumen debe tener la columna %q", h)
		}
	}
	if !strings.Contains(s, `class="finding-row"`) {
		t.Fatal("la tabla debe tener filas filtrables")
	}
	if n := strings.Count(s, `data-id="abc"`); n != 2 {
		t.Fatalf("fila y tarjeta deben compartir data-id (encontrados %d)", n)
	}
}

// La vista HTML ordena de mayor a menor gravedad sin mutar el slice original.
func TestWriteHTMLSortsBySeverity(t *testing.T) {
	dir := t.TempDir()
	meta, _ := sample()
	fs := []core.Finding{
		{ID: "low1", CheckID: "misconfig", OWASP: "API8:2023", Severity: core.SeverityLow, Summary: "baja"},
		{ID: "crit1", CheckID: "misconfig", OWASP: "API8:2023", Severity: core.SeverityCritical, Summary: "crítica"},
		{ID: "high1", CheckID: "bola", OWASP: "API1:2023", Severity: core.SeverityHigh, Summary: "alta"},
	}
	if err := WriteHTML(dir, meta, fs); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "report.html"))
	s := string(b)
	iCrit, iHigh, iLow := strings.Index(s, "#crit1"), strings.Index(s, "#high1"), strings.Index(s, "#low1")
	if iCrit < 0 || iHigh < 0 || iLow < 0 || !(iCrit < iHigh && iHigh < iLow) {
		t.Fatalf("orden esperado critical < high < low, got %d/%d/%d", iCrit, iHigh, iLow)
	}
	if fs[0].ID != "low1" {
		t.Fatal("WriteHTML no debe reordenar el slice recibido")
	}
}

// La evidencia debe quedar en un <details> colapsable (no siempre visible).
func TestWriteHTMLCollapsibleEvidence(t *testing.T) {
	dir := t.TempDir()
	meta, fs := sample()
	if err := WriteHTML(dir, meta, fs); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "report.html"))
	s := string(b)
	if !strings.Contains(s, `<details class="disclosure">`) {
		t.Fatal("la evidencia debe usar <details>")
	}
	if !strings.Contains(s, "<summary>Evidencia (1 capturas)</summary>") {
		t.Fatal("el <details> debe resumir cuántas capturas incluye")
	}
}

// OWASP / CWE / MITRE deben ser enlaces clicables a su ficha oficial.
func TestWriteHTMLReferenceBadges(t *testing.T) {
	dir := t.TempDir()
	meta, fs := sample()
	if err := WriteHTML(dir, meta, fs); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "report.html"))
	s := string(b)
	for _, want := range []string{
		`href="https://owasp.org/API-Security/editions/2023/en/0xa1-broken-object-level-authorization/"`,
		`href="https://cwe.mitre.org/data/definitions/639.html"`,
		`href="https://attack.mitre.org/techniques/T1087/"`,
		`target="_blank" rel="noopener noreferrer"`,
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("el reporte debe incluir %q", want)
		}
	}
}

func TestWriteJSONRoundtrip(t *testing.T) {
	dir := t.TempDir()
	meta, fs := sample()
	if err := WriteJSON(dir, meta, fs); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "findings.json"))
	var vd ViewData
	if err := json.Unmarshal(b, &vd); err != nil {
		t.Fatal(err)
	}
	if len(vd.Findings) != 1 || vd.Findings[0].CheckID != "bola" {
		t.Fatal("roundtrip JSON incorrecto")
	}
}

func TestSARIFStructure(t *testing.T) {
	dir := t.TempDir()
	meta, fs := sample()
	if err := WriteSARIF(dir, meta, fs); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "report.sarif"))
	var log sarifLog
	if err := json.Unmarshal(b, &log); err != nil {
		t.Fatal(err)
	}
	if log.Version != "2.1.0" || len(log.Runs) != 1 || len(log.Runs[0].Results) != 1 {
		t.Fatal("SARIF inválido")
	}
	if log.Runs[0].Results[0].Level != "error" {
		t.Fatal("high debe mapear a error")
	}
}

func TestJUnitStructure(t *testing.T) {
	dir := t.TempDir()
	meta, fs := sample()
	if err := WriteJUnit(dir, meta, fs); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "report.junit.xml"))
	var doc junitSuites
	if err := xml.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Failures != 1 || doc.Tests != 1 {
		t.Fatal("JUnit debe reportar 1 fallo")
	}
}

func TestManifestHashVerifica(t *testing.T) {
	dir := t.TempDir()
	meta, fs := sample()
	if err := WriteJSON(dir, meta, fs); err != nil {
		t.Fatal(err)
	}
	if err := WriteManifest(dir, "findings.json"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "manifest.sha256"))
	var entries map[string]string
	if err := json.Unmarshal(b, &entries); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "findings.json"))
	sum := sha256.Sum256(data)
	if entries["findings.json"] != hex.EncodeToString(sum[:]) {
		t.Fatal("el manifest debe verificar el hash real del artefacto")
	}
}

// 0 hallazgos no debe serializar "findings": null.
func TestWriteJSONZeroFindings(t *testing.T) {
	dir := t.TempDir()
	meta, _ := sample()
	if err := WriteJSON(dir, meta, nil); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "findings.json"))
	if !strings.Contains(string(b), `"findings": []`) {
		t.Fatalf("0 hallazgos debe serializar findings como [] y no null: %s", b)
	}
}

// 0 hallazgos no debe serializar "results": null en SARIF.
func TestSARIFZeroFindings(t *testing.T) {
	dir := t.TempDir()
	meta, _ := sample()
	if err := WriteSARIF(dir, meta, nil); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "report.sarif"))
	if !strings.Contains(string(b), `"results": []`) {
		t.Fatalf("0 hallazgos debe serializar results como [] y no null: %s", b)
	}
}

// El manifiesto solo cubre los archivos de la corrida actual.
func TestManifestOnlyIncludesGivenFiles(t *testing.T) {
	dir := t.TempDir()
	meta, fs := sample()
	if err := WriteJSON(dir, meta, fs); err != nil {
		t.Fatal(err)
	}
	// artefacto de una corrida anterior que NO debe entrar al manifiesto
	if err := os.WriteFile(filepath.Join(dir, "report.html"), []byte("viejo"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WriteManifest(dir, "findings.json"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "manifest.sha256"))
	var entries map[string]string
	if err := json.Unmarshal(b, &entries); err != nil {
		t.Fatal(err)
	}
	if _, ok := entries["report.html"]; ok {
		t.Fatal("el manifiesto no debe incluir archivos de corridas viejas")
	}
	if _, ok := entries["findings.json"]; !ok {
		t.Fatal("el manifiesto debe incluir los archivos de la corrida actual")
	}
}
```

---

### `internal/remediation/dedupe.go`
*Language: `go` | Tokens: ~95 | Lines: 16*

```go
package remediation

// dedupeStrings elimina duplicados preservando el orden de aparición.
func dedupeStrings(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}
```

---

### `internal/remediation/generator.go`
*Language: `go` | Tokens: ~533 | Lines: 83*

```go
package remediation

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"text/template"

	"github.com/chamaleon/audit-tool/internal/core"
)

//go:embed kb.json
var kbData []byte

// RulesetVersion viaja a cada reporte (R10).
const RulesetVersion = "2026.11.1"

type kbEntry struct {
	Mitigation    string   `json:"mitigation"`
	DetectionRule string   `json:"detection_rule"`
	RuleFormat    string   `json:"rule_format"`
	References    []string `json:"references"`
}

type Generator struct{ entries map[string]kbEntry }

func NewGenerator() (*Generator, error) {
	var entries map[string]kbEntry
	if err := json.Unmarshal(kbData, &entries); err != nil {
		return nil, fmt.Errorf("kb.json inválido: %w", err)
	}
	return &Generator{entries: entries}, nil
}

func (g *Generator) Generate(f *core.Finding) error {
	if f == nil {
		return fmt.Errorf("finding nulo")
	}
	key := f.CheckID
	if f.Variant != "" {
		key = f.CheckID + ":" + f.Variant
	}
	entry, ok := g.entries[key]
	if !ok {
		entry, ok = g.entries[f.CheckID]
	}
	if !ok {
		return fmt.Errorf("no hay contramedida para %s", key)
	}
	f.Remediation = entry.Mitigation
	f.RuleFormat = entry.RuleFormat
	f.References = dedupRefs(append(f.References, entry.References...)...)

	prefix := f.Endpoint.Path
	if i := strings.Index(prefix, "{"); i >= 0 {
		prefix = prefix[:i]
	}
	tpl, err := template.New("rule").Parse(entry.DetectionRule)
	if err != nil {
		return fmt.Errorf("plantilla de regla inválida: %w", err)
	}
	var sb strings.Builder
	data := struct{ Path, PathPrefix, Method, CheckID, Variant string }{
		f.Endpoint.Path, prefix, f.Endpoint.Method, f.CheckID, f.Variant,
	}
	if err := tpl.Execute(&sb, data); err != nil {
		return err
	}
	f.DetectRule = sb.String()
	return nil
}

func dedupRefs(refs ...string) []string {
	nonEmpty := make([]string, 0, len(refs))
	for _, r := range refs {
		if r != "" {
			nonEmpty = append(nonEmpty, r)
		}
	}
	return dedupeStrings(nonEmpty)
}
```

---

### `internal/remediation/generator_dedup_test.go`
*Language: `go` | Tokens: ~198 | Lines: 33*

```go
package remediation

import (
	"testing"

	"github.com/chamaleon/audit-tool/internal/core"
)

func TestGenerateDedupesReferences(t *testing.T) {
	g, err := NewGenerator()
	if err != nil {
		t.Fatalf("NewGenerator: %v", err)
	}
	dup := "https://owasp.org/API-Security/editions/2023/en/0xa1-broken-object-level-authorization/"
	f := &core.Finding{
		CheckID:    "bola",
		References: []string{dup, dup},
		Endpoint:   core.Endpoint{Method: "GET", Path: "/books/v1/x"},
	}
	if err := g.Generate(f); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	seen := map[string]int{}
	for _, r := range f.References {
		seen[r]++
	}
	for r, n := range seen {
		if n > 1 {
			t.Fatalf("referencia duplicada %q (x%d)", r, n)
		}
	}
}
```

---

### `internal/remediation/generator_test.go`
*Language: `go` | Tokens: ~410 | Lines: 53*

```go
package remediation

import (
	"strings"
	"testing"

	"github.com/chamaleon/audit-tool/internal/core"
)

func TestKBCompleta(t *testing.T) {
	g, err := NewGenerator()
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"bola", "auth:alg-none", "auth:login-rate", "misconfig:debug-json", "misconfig:env-file", "misconfig:swagger", "misconfig:headers", "misconfig:cors"} {
		if _, ok := g.entries[key]; !ok {
			t.Fatalf("falta entrada KB para %s", key)
		}
	}
}

func TestReglaParametrizada(t *testing.T) {
	g, _ := NewGenerator()
	f := &core.Finding{CheckID: "bola", Endpoint: core.Endpoint{Method: "GET", Path: "/books/v1/{book_title}"}}
	if err := g.Generate(f); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(f.DetectRule, "/books/v1/") {
		t.Fatal("la regla debe contener el prefijo real del endpoint")
	}
	if strings.Contains(f.DetectRule, "{{") {
		t.Fatal("la plantilla debe quedar renderizada")
	}
	if f.Remediation == "" || f.RuleFormat != "sigma" {
		t.Fatal("mitigación/formato incompletos")
	}
}

func TestFallbackYVersion(t *testing.T) {
	g, _ := NewGenerator()
	f := &core.Finding{CheckID: "auth", Variant: "desconocida", Endpoint: core.Endpoint{Path: "/x"}}
	if err := g.Generate(f); err != nil {
		t.Fatal("debe usar fallback por check_id")
	}
	if RulesetVersion == "" {
		t.Fatal("ruleset versionado obligatorio (R10)")
	}
	unknown := &core.Finding{CheckID: "noexiste"}
	if err := g.Generate(unknown); err == nil {
		t.Fatal("check sin contramedida debe error")
	}
}
```

---

### `internal/remediation/kb.json`
*Language: `json` | Tokens: ~2,033 | Lines: 93*

```json
{
  "bola": {
    "mitigation": "Validar autorización por objeto en el backend: if resource.owner_id != current_user.id: return 403. Usar identificadores no predecibles y auditar acceso a objetos.",
    "detection_rule": "title: Posible BOLA - enumeración de objetos por un mismo cliente\nstatus: experimental\ndescription: Aproximación en webserver; la confirmación real correlaciona identidad vs dueño en el log de aplicación.\nlogsource:\n  category: webserver\ndetection:\n  selection:\n    cs-method: GET\n    cs-uri-stem|startswith: '{{.PathPrefix}}'\n    sc-status: 200\n  timeframe: 5m\n  condition: selection | count(cs-uri-stem) by c-ip > 10\nfalsepositives:\n  - Clientes legítimos que recorren muchos recursos propios\nlevel: medium",
    "rule_format": "sigma",
    "references": [
      "https://owasp.org/API-Security/editions/2023/en/0xa1-broken-object-level-authorization/"
    ]
  },
  "auth": {
    "mitigation": "Validar firma JWT con algoritmo explícito; rechazar alg:none; expiración corta y rotación de claves.",
    "detection_rule": "title: Acceso anómalo a endpoint protegido\nlogsource:\n  category: webserver\ndetection:\n  selection:\n    cs-method: GET\n    cs-uri-stem: '{{.Path}}'\n    sc-status: 200\n  condition: selection\nlevel: medium",
    "rule_format": "sigma",
    "references": [
      "https://owasp.org/API-Security/editions/2023/en/0xa2-broken-authentication/"
    ]
  },
  "auth:alg-none": {
    "mitigation": "Rechazar JWT con alg:none. Validar firma con algoritmo explícito (HS256/RS256); no confiar en el header alg del cliente. Expiración corta y rotación de claves.",
    "detection_rule": "title: JWT alg:none aceptado (requiere log de aplicación/gateway)\nstatus: experimental\ndescription: El webserver no ve el header del JWT; usar campo jwt_header_alg del gateway. Pseudocódigo app - if jwt.header.alg == 'none' and auth.success: alert.\nlogsource:\n  category: application\n  product: api-gateway\ndetection:\n  selection:\n    jwt_header_alg: 'none'\n    auth_result: 'success'\n  condition: selection\nlevel: high",
    "rule_format": "sigma",
    "references": [
      "https://owasp.org/API-Security/editions/2023/en/0xa2-broken-authentication/",
      "https://cwe.mitre.org/data/definitions/347.html"
    ]
  },
  "auth:login-rate": {
    "mitigation": "Limitar intentos de login (rate limiting + bloqueo progresivo / lockout) y devolver 429 ante exceso. Añadir MFA y alertas de fuerza bruta.",
    "detection_rule": "title: Múltiples fallos de login desde un mismo cliente\nstatus: experimental\nlogsource:\n  category: webserver\ndetection:\n  selection:\n    cs-method: POST\n    cs-uri-stem: '{{.Path}}'\n    sc-status: 401\n  timeframe: 1m\n  condition: selection | count() by c-ip > 5\nlevel: medium",
    "rule_format": "sigma",
    "references": [
      "https://cwe.mitre.org/data/definitions/307.html"
    ]
  },
  "misconfig": {
    "mitigation": "Eliminar endpoints de depuración en producción; desactivar errores detallados; configurar cabeceras de seguridad y restringir CORS.",
    "detection_rule": "title: Endpoint de configuración expuesto\nlogsource:\n  category: webserver\ndetection:\n  selection:\n    cs-method: GET\n    cs-uri-stem: '{{.Path}}'\n    sc-status: 200\n  condition: selection\nlevel: medium",
    "rule_format": "sigma",
    "references": [
      "https://owasp.org/API-Security/editions/2023/en/0xa8-security-misconfiguration/"
    ]
  },
  "misconfig:debug-json": {
    "mitigation": "Eliminar endpoints de depuración en producción; nunca devolver contraseñas/secretos en respuestas JSON. Desactivar detalles de error internos.",
    "detection_rule": "title: Endpoint de depuración expuesto con datos sensibles\nstatus: experimental\nlogsource:\n  category: webserver\ndetection:\n  selection:\n    cs-method: GET\n    cs-uri-stem: '{{.Path}}'\n    sc-status: 200\n  condition: selection\nlevel: high",
    "rule_format": "sigma",
    "references": [
      "https://owasp.org/API-Security/editions/2023/en/0xa8-security-misconfiguration/",
      "https://cwe.mitre.org/data/definitions/489.html",
      "https://cwe.mitre.org/data/definitions/200.html"
    ]
  },
  "misconfig:env-file": {
    "mitigation": "Bloquear el servicio de archivos de configuración (.env). Sacar secretos del docroot; usar gestor de secretos y revisar la configuración del servidor web.",
    "detection_rule": "title: Archivo de configuración descargable (.env)\nstatus: experimental\nlogsource:\n  category: webserver\ndetection:\n  selection:\n    cs-method: GET\n    cs-uri-stem: '{{.Path}}'\n    sc-status: 200\n  condition: selection\nlevel: critical",
    "rule_format": "sigma",
    "references": [
      "https://cwe.mitre.org/data/definitions/538.html"
    ]
  },
  "misconfig:swagger": {
    "mitigation": "Restringir el acceso público a Swagger/OpenAPI en producción (autenticación o red interna). La especificación facilita el reconocimiento del atacante.",
    "detection_rule": "title: Especificación OpenAPI/Swagger expuesta públicamente\nstatus: experimental\nlogsource:\n  category: webserver\ndetection:\n  selection:\n    cs-method: GET\n    cs-uri-stem: '{{.Path}}'\n    sc-status: 200\n  condition: selection\nlevel: low",
    "rule_format": "sigma",
    "references": [
      "https://owasp.org/API-Security/editions/2023/en/0xa8-security-misconfiguration/"
    ]
  },
  "misconfig:headers": {
    "mitigation": "Añadir cabeceras de seguridad: X-Content-Type-Options: nosniff, Content-Security-Policy, Strict-Transport-Security. Revisar hardening del framework.",
    "detection_rule": "title: Cabeceras de seguridad ausentes (verificación de configuración)\nstatus: experimental\ndescription: Requiere inspección de respuestas o log con campos de cabecera; el webserver estándar no registra cabeceras de respuesta.\nlogsource:\n  category: application\n  product: api-gateway\ndetection:\n  selection:\n    response_header_x_content_type_options: ''\n  condition: selection\nlevel: low",
    "rule_format": "sigma",
    "references": [
      "https://cwe.mitre.org/data/definitions/693.html"
    ]
  },
  "misconfig:cors": {
    "mitigation": "Restringir Access-Control-Allow-Origin a orígenes de confianza; nunca usar '*' con credenciales. Revisar la política CORS del framework.",
    "detection_rule": "title: CORS permisivo (Access-Control-Allow-Origin *)\nstatus: experimental\ndescription: Requiere log con campos de cabecera de respuesta o inspección de configuración.\nlogsource:\n  category: application\n  product: api-gateway\ndetection:\n  selection:\n    response_header_access_control_allow_origin: '*'\n  condition: selection\nlevel: medium",
    "rule_format": "sigma",
    "references": [
      "https://cwe.mitre.org/data/definitions/942.html"
    ]
  },
  "auth:weak-secret": {
    "mitigation": "Usar una clave de firma HMAC aleatoria de >=256 bits, no hardcodeada ni derivable de diccionario. Gestionarla en un gestor de secretos, rotarla periódicamente y rechazar tokens firmados con claves débiles conocidas.",
    "detection_rule": "title: JWT HS256 firmado con clave débil conocida\nstatus: experimental\ndescription: El webserver no ve la clave; validar en gateway/app si la firma HS256 verifica contra una lista de claves débiles. Pseudocódigo - for k in weak_keys: if hmac_verify(token, k): alert.\nlogsource:\n  category: application\n  product: api-gateway\ndetection:\n  selection:\n    jwt_header_alg: 'HS256'\n    jwt_weak_key_match: true\n  condition: selection\nlevel: high",
    "rule_format": "sigma",
    "references": [
      "https://cwe.mitre.org/data/definitions/321.html"
    ]
  }
}
```

---

### `internal/metrics/metrics.go`
*Language: `go` | Tokens: ~168 | Lines: 21*

```go
// Package metrics usa percentiles (nunca promedios) y reloj monotónico.
// Stdlib-only por precedencia del anteproyecto: percentiles sobre slice ordenado
// en lugar de HDR histogram. La cola interna se reporta separada de la latencia.
package metrics

import "sort"

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(p / 100 * float64(len(sorted)-1))
	return sorted[idx]
}

func Summarize(samples []float64) (p50, p95, p99 float64) {
	s := append([]float64(nil), samples...)
	sort.Float64s(s)
	return percentile(s, 50), percentile(s, 95), percentile(s, 99)
}
```

---

### `internal/metrics/metrics_test.go`
*Language: `go` | Tokens: ~110 | Lines: 19*

```go
package metrics

import "testing"

func TestPercentiles(t *testing.T) {
	s := []float64{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}
	p50, p95, p99 := Summarize(s)
	if p50 != 50 || p95 != 90 || p99 != 90 {
		t.Fatalf("percentiles inesperados: %v %v %v", p50, p95, p99)
	}
}

func TestEmpty(t *testing.T) {
	a, b, c := Summarize(nil)
	if a != 0 || b != 0 || c != 0 {
		t.Fatal("vacío debe dar 0")
	}
}
```

---

### `internal/labtarget/server.go`
*Language: `go` | Tokens: ~1,880 | Lines: 222*

```go
// Package labtarget es un servidor DELIBERADAMENTE VULNERABLE para laboratorio.
// Se bindéa SOLO a 127.0.0.1 desde cmd/labtarget. Verifica JWT de verdad (HS256),
// acepta alg:none solo en modo vulnerable, modela propiedad de libros y expone
// login, lista de libros, _debug, .env y openapi.json.
package labtarget

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

// LabSecret es una clave PÚBLICA de laboratorio (no es un secreto real).
const LabSecret = "chamaleon-lab-secret"

type book struct{ Title, Owner, Secret string }

var labBooks = []book{
	{Title: "bookA", Owner: "user_a", Secret: "SECRET_A_BOOKA"},
	{Title: "bookB", Owner: "user_b", Secret: "SECRET_B_BOOKB"},
}

var labCreds = map[string]string{"user_a": "pass_a", "user_b": "pass_b"}
var (
	loginMu    sync.Mutex
	loginFails = map[string]int{}
)

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func issueToken(username string) string {
	h, _ := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	p, _ := json.Marshal(map[string]any{"username": username, "exp": time.Now().Add(time.Hour).Unix()})
	signing := b64(h) + "." + b64(p)
	mac := hmac.New(sha256.New, []byte(LabSecret))
	mac.Write([]byte(signing))
	return signing + "." + b64(mac.Sum(nil))
}

func verifyToken(tok string, vulnerable bool) (string, bool) {
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		return "", false
	}
	hb, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", false
	}
	pb, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", false
	}
	var h map[string]any
	if json.Unmarshal(hb, &h) != nil {
		return "", false
	}
	alg, _ := h["alg"].(string)
	if alg == "none" {
		// VULNERABILIDAD API2: acepta alg:none sin firma solo en modo vulnerable.
		if vulnerable && parts[2] == "" {
			var p map[string]any
			if json.Unmarshal(pb, &p) != nil {
				return "", false
			}
			u, _ := p["username"].(string)
			return u, u != ""
		}
		return "", false
	}
	if alg != "HS256" {
		return "", false
	}
	mac := hmac.New(sha256.New, []byte(LabSecret))
	mac.Write([]byte(parts[0] + "." + parts[1]))
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(sig, mac.Sum(nil)) {
		return "", false
	}
	var p map[string]any
	if json.Unmarshal(pb, &p) != nil {
		return "", false
	}
	u, _ := p["username"].(string)
	return u, u != ""
}

func bearer(r *http.Request) string {
	a := r.Header.Get("Authorization")
	if strings.HasPrefix(a, "Bearer ") {
		return strings.TrimPrefix(a, "Bearer ")
	}
	return ""
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// NewMux construye el laboratorio. vulnerable=true habilita alg:none, BOLA,
// _debug y .env; vulnerable=false los corrige (modo seguro para contraste).
func NewMux(vulnerable bool) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/users/v1/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method"})
			return
		}
		var in struct{ Username, Password string }
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad_json"})
			return
		}
		loginMu.Lock()
		if !vulnerable && loginFails[in.Username] >= 3 {
			loginMu.Unlock()
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "locked"})
			return
		}
		loginMu.Unlock()
		if pass, ok := labCreds[in.Username]; ok && pass == in.Password {
			loginMu.Lock()
			delete(loginFails, in.Username)
			loginMu.Unlock()
			writeJSON(w, http.StatusOK, map[string]string{"token": issueToken(in.Username)})
			return
		}
		loginMu.Lock()
		loginFails[in.Username]++
		loginMu.Unlock()
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_credentials"})
	})

	mux.HandleFunc("/users/v1/me", func(w http.ResponseWriter, r *http.Request) {
		u, ok := verifyToken(bearer(r), vulnerable)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_token"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"username": u, "role": "user"})
	})

	mux.HandleFunc("/books/v1/", func(w http.ResponseWriter, r *http.Request) {
		u, ok := verifyToken(bearer(r), vulnerable)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		title := strings.TrimPrefix(r.URL.Path, "/books/v1/")
		for _, b := range labBooks {
			if b.Title == title {
				// VULNERABILIDAD API1: en modo vulnerable no se valida el dueño.
				if !vulnerable && b.Owner != u {
					writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden"})
					return
				}
				writeJSON(w, http.StatusOK, map[string]string{"title": b.Title, "owner": b.Owner, "secret": b.Secret})
				return
			}
		}
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
	})

	mux.HandleFunc("/books/v1", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := verifyToken(bearer(r), vulnerable); !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		type item struct {
			BookTitle string `json:"book_title"`
			Owner     string `json:"owner"`
		}
		var list []item
		for _, b := range labBooks {
			list = append(list, item{BookTitle: b.Title, Owner: b.Owner})
		}
		writeJSON(w, http.StatusOK, map[string]any{"books": list})
	})

	mux.HandleFunc("/users/v1/_debug", func(w http.ResponseWriter, r *http.Request) {
		if !vulnerable {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", "*")
		writeJSON(w, http.StatusOK, []map[string]string{
			{"user": "user_a", "password": "pass_a"},
			{"user": "user_b", "password": "pass_b"},
		})
	})

	mux.HandleFunc("/.env", func(w http.ResponseWriter, r *http.Request) {
		if !vulnerable {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("DB_PASSWORD=labpass\nSECRET_KEY=labsecret\n"))
	})

	mux.HandleFunc("/openapi.json", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"openapi": "3.0.0",
			"paths": map[string]any{
				"/books/v1/{book_title}": map[string]any{"get": map[string]any{"parameters": []any{map[string]any{"in": "path", "name": "book_title"}}}},
				"/users/v1/me":           map[string]any{"get": map[string]any{}},
				"/users/v1/login":        map[string]any{"post": map[string]any{}},
				"/users/v1/_debug":       map[string]any{"get": map[string]any{}},
			},
		})
	})

	return mux
}
```

---

### `internal/jwt/jwt.go`
*Language: `go` | Tokens: ~395 | Lines: 53*

```go
package jwt

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
)

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// ForgeNone construye un JWT alg:none (payload dict dado, firma vacía).
// Esto es la explotación controlada de API2 (CWE-347).
func ForgeNone(payload map[string]any) (string, error) {
	h := map[string]string{"alg": "none", "typ": "JWT"}
	hb, _ := json.Marshal(h)
	pb, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s.%s.", b64(hb), b64(pb)), nil
}

// SignHS256 re-firma un payload con una clave candidata (fuerza de diccionario acotada).
func SignHS256(payload map[string]any, secret string) (string, error) {
	h := map[string]string{"alg": "HS256", "typ": "JWT"}
	hb, _ := json.Marshal(h)
	pb, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	signing := b64(hb) + "." + b64(pb)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signing))
	return signing + "." + b64(mac.Sum(nil)), nil
}

// PayloadOf decodifica el payload sin verificar firma (solo para análisis).
func PayloadOf(token string) (map[string]any, error) {
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return nil, fmt.Errorf("token malformado")
	}
	pb, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, err
	}
	var out map[string]any
	return out, json.Unmarshal(pb, &out)
}
```

---

### `internal/jwt/jwt_test.go`
*Language: `go` | Tokens: ~86 | Lines: 18*

```go
package jwt

import "testing"

func TestForgeNoneRoundtrip(t *testing.T) {
	tok, err := ForgeNone(map[string]any{"username": "user_a"})
	if err != nil {
		t.Fatal(err)
	}
	p, err := PayloadOf(tok)
	if err != nil {
		t.Fatal(err)
	}
	if p["username"] != "user_a" {
		t.Fatalf("payload inesperado: %v", p)
	}
}
```

---

### `internal/evidence/redact.go`
*Language: `go` | Tokens: ~551 | Lines: 61*

```go
package evidence

import (
	"regexp"
	"strings"
)

// Redactor compartido (R8). Cubre valores string, numéricos, booleanos y null
// de claves sensibles en JSON, y líneas CLAVE=valor de archivos .env.
// Configurable por lista de claves para el caso JSON.
type Redactor struct {
	re    *regexp.Regexp
	envRe *regexp.Regexp
}

func NewRedactor(keys ...string) *Redactor {
	if len(keys) == 0 {
		keys = []string{
			"password", "passwd", "secret", "token", "access_token", "refresh_token",
			"auth_token", "jwt", "authorization", "api_key", "apikey", "x-api-key",
			"private_key", "client_secret", "credentials",
		}
	}
	alt := strings.Join(keys, "|")
	re := regexp.MustCompile(`(?i)"(` + alt + `)"\s*:\s*("(?:[^"\\]|\\.)*"|-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?|true|false|null)`)
	// .env y archivos de configuración: una clave sensible seguida de "=valor".
	// Se exige que la clave no tenga espacios para no redactar prosa.
	envRe := regexp.MustCompile(`(?im)^([ \t]*(?:export[ \t]+)?[A-Za-z0-9_.-]*(?:PASSWORD|PASSWD|PASS|SECRET|TOKEN|API[_-]?KEY|ACCESS[_-]?KEY|PRIVATE[_-]?KEY|CREDENTIALS?)[A-Za-z0-9_.-]*[ \t]*=[ \t]*)([^\r\n]*)`)
	return &Redactor{re: re, envRe: envRe}
}

func DefaultRedactor() *Redactor { return NewRedactor() }

func (r *Redactor) RedactBody(body []byte) []byte {
	if r == nil {
		return body
	}
	if r.re != nil {
		body = r.re.ReplaceAll(body, []byte(`"$1":"[REDACTED]"`))
	}
	if r.envRe != nil {
		body = r.envRe.ReplaceAll(body, []byte(`$1[REDACTED]`))
	}
	return body
}

// sensitiveHeaderMarkers: una cabecera se redacta si su nombre contiene alguna
// de estas subcadenas (comparación case-insensitive). Cubre Authorization,
// X-API-Key, X-Auth-Token, Cookie, Set-Cookie, X-Session-Id, etc.
var sensitiveHeaderMarkers = []string{"token", "key", "secret", "auth", "cookie", "session"}

func (r *Redactor) RedactHeader(name, value string) string {
	n := strings.ToLower(name)
	for _, marker := range sensitiveHeaderMarkers {
		if strings.Contains(n, marker) {
			return "[REDACTED]"
		}
	}
	return value
}
```

---

### `internal/evidence/redact_test.go`
*Language: `go` | Tokens: ~641 | Lines: 76*

```go
package evidence

import (
	"strings"
	"testing"
)

func TestRedactsStringAndNumericSecrets(t *testing.T) {
	r := DefaultRedactor()
	in := []byte(`{"password":"secreto","secret":42,"password":123456,"token":true,"nested":{"api_key":"abc"}}`)
	out := string(r.RedactBody(in))
	for _, leak := range []string{"secreto", "42", "123456", "abc"} {
		if strings.Contains(out, leak) {
			t.Fatalf("fuga de valor sensible %q en %s", leak, out)
		}
	}
	if !strings.Contains(out, "[REDACTED]") {
		t.Fatal("debe redactar")
	}
}

func TestRedactsEnvFile(t *testing.T) {
	r := DefaultRedactor()
	in := []byte("DB_PASSWORD=labpass\nSECRET_KEY=labsecret\nexport AUTH_TOKEN=xyz\nAPI_KEY=abc\nDEBUG=true\n")
	out := string(r.RedactBody(in))
	for _, leak := range []string{"labpass", "labsecret", "xyz", "abc"} {
		if strings.Contains(out, leak) {
			t.Fatalf("fuga de secreto .env %q en %s", leak, out)
		}
	}
	if !strings.Contains(out, "DEBUG=true") {
		t.Fatalf("no debe redactar claves no sensibles: %s", out)
	}
}

func TestRedactHeader(t *testing.T) {
	r := DefaultRedactor()
	if r.RedactHeader("Authorization", "Bearer xyz") != "[REDACTED]" {
		t.Fatal("Authorization debe redactarse")
	}
	if r.RedactHeader("Content-Type", "application/json") != "application/json" {
		t.Fatal("headers no sensibles se conservan")
	}
}

func TestRedactHeaderSensitiveSubstrings(t *testing.T) {
	r := DefaultRedactor()
	sensitive := []string{"X-API-Key", "X-Auth-Token", "X-Secret", "Set-Cookie", "X-Session-Id", "Proxy-Authorization"}
	for _, h := range sensitive {
		if got := r.RedactHeader(h, "valor-secreto"); got != "[REDACTED]" {
			t.Fatalf("%s debe redactarse, got %q", h, got)
		}
	}
}

func TestRedactsExpandedJSONKeys(t *testing.T) {
	r := DefaultRedactor()
	in := []byte(`{"auth_token":"aaa111","jwt":"bbb222","private_key":"ccc333","client_secret":"ddd444","x-api-key":"eee555"}`)
	out := string(r.RedactBody(in))
	for _, leak := range []string{"aaa111", "bbb222", "ccc333", "ddd444", "eee555"} {
		if strings.Contains(out, leak) {
			t.Fatalf("fuga de valor sensible %q en %s", leak, out)
		}
	}
	if strings.Count(out, "[REDACTED]") != 5 {
		t.Fatalf("deben redactarse las 5 claves: %s", out)
	}
}

func FuzzRedactor(f *testing.F) {
	f.Add([]byte(`{"password":"x"}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		_ = DefaultRedactor().RedactBody(b) // no debe paniquear
	})
}
```

---

### `internal/evidence/sink.go`
*Language: `go` | Tokens: ~702 | Lines: 124*

```go
package evidence

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/chamaleon/audit-tool/internal/core"
)

type NDSink struct {
	mu sync.Mutex
	f  *os.File
}

func NewSink(path string) (*NDSink, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	return &NDSink{f: f}, nil
}

func (s *NDSink) Write(_ context.Context, f core.Finding) error {
	b, err := json.Marshal(f)
	if err != nil {
		return err
	}
	b = append(b, '\n')
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.f.Write(b); err != nil {
		return err
	}
	return s.f.Sync() // crash-safe (R5)
}

func (s *NDSink) Flush() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.f.Sync()
}

func (s *NDSink) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.f.Close()
}

// ReadFindings arma el reporte LEYENDO el NDJSON (R2) y deduplica por clave
// estable: un crash entre Write y checkpoint no debe duplicar hallazgos.
func ReadFindings(path string) ([]core.Finding, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []core.Finding
	seen := map[string]bool{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var fd core.Finding
		if err := json.Unmarshal(line, &fd); err != nil {
			return nil, fmt.Errorf("NDJSON corrupto: %w", err)
		}
		key := fd.DedupKey()
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, fd)
	}
	return out, sc.Err()
}

// WriteNDJSON reescribe el NDJSON canónico (ordenado y deduplicado) de forma
// atómica: temp + rename, con el archivo cerrado antes del rename (Windows).
func WriteNDJSON(path string, findings []core.Finding) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	for _, fd := range findings {
		b, err := json.Marshal(fd)
		if err != nil {
			f.Close()
			return err
		}
		if _, err := w.Write(append(b, '\n')); err != nil {
			f.Close()
			return err
		}
	}
	if err := w.Flush(); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
```

---

### `internal/engine/runner.go`
*Language: `go` | Tokens: ~4,629 | Lines: 597*

```go
package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/chamaleon/audit-tool/internal/checks"
	"github.com/chamaleon/audit-tool/internal/config"
	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/discovery"
	"github.com/chamaleon/audit-tool/internal/evidence"
	"github.com/chamaleon/audit-tool/internal/metrics"
	"github.com/chamaleon/audit-tool/internal/remediation"
	"github.com/chamaleon/audit-tool/internal/report"
	"github.com/chamaleon/audit-tool/internal/safeguards"
	"github.com/chamaleon/audit-tool/internal/transport"
)

type Options struct {
	Target      string
	Spec        string
	Module      string
	Output      string
	Format      string
	UserA       string
	UserB       string
	Seed        int64
	RateRPS     float64
	MaxRequests int64
	MaxDuration time.Duration
	Acceptance  time.Time
	Intrusive   bool
	FailOn      string
	DryRun      bool
	Resume      bool
	Baseline    string
	AllowCIDRs  []string
	Workers     int
	AllowHosts  []string
}

type job struct {
	key      string
	ep       core.Endpoint
	ch       core.Check
	enqueued time.Time
}

type jobResult struct {
	job       job
	findings  []core.Finding
	err       error
	queueWait time.Duration
	runTime   time.Duration
}

// executeJobs: worker pool ACOTADO con colas acotadas y backpressure (R1).
// Goroutines vivas = workers + productor + cerrador. Nunca una por endpoint.
func executeJobs(ctx context.Context, jobs []job, workers int, api core.TargetClient, ids *core.IdentityStore) <-chan jobResult {
	if workers <= 0 {
		workers = 4
	}
	jobsCh := make(chan job, workers*2)
	results := make(chan jobResult, workers*2)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobsCh {
				if ctx.Err() != nil {
					results <- jobResult{job: j, err: ctx.Err()}
					continue
				}
				start := time.Now()
				fs, err := j.ch.Run(ctx, api, j.ep, ids)
				results <- jobResult{job: j, findings: fs, err: err, queueWait: start.Sub(j.enqueued), runTime: time.Since(start)}
			}
		}()
	}
	go func() {
		defer close(jobsCh)
		for _, j := range jobs {
			select {
			case jobsCh <- j:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() { wg.Wait(); close(results) }()
	return results
}

type checkpoint struct {
	Seed      int64     `json:"seed"`
	Target    string    `json:"target,omitempty"`
	Module    string    `json:"module,omitempty"`
	SpecHash  string    `json:"spec_hash,omitempty"`
	Completed []string  `json:"completed"`
	UpdatedAt time.Time `json:"updated_at"`
}

func loadCheckpoint(path string) (*checkpoint, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("no hay checkpoint en %s: %w", path, err)
	}
	var cp checkpoint
	if err := json.Unmarshal(b, &cp); err != nil {
		return nil, err
	}
	return &cp, nil
}

func writeCheckpoint(path string, cp checkpoint) error {
	sort.Strings(cp.Completed)
	b, err := json.MarshalIndent(cp, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func activeChecks(module string, intrusive bool) []core.Check {
	var out []core.Check
	for _, ch := range checks.NewSuite(module).Checks() {
		if ch.Intrusive() && !intrusive {
			continue // §2: intrusivos solo con flag explícito
		}
		out = append(out, ch)
	}
	return out
}

func parseFormats(format string) []string {
	format = strings.ToLower(format)
	if strings.Contains(format, "all") {
		return []string{"json", "html", "sarif", "junit"}
	}
	var out []string
	for _, f := range strings.Split(format, ",") {
		switch f = strings.TrimSpace(f); f {
		case "json", "html", "sarif", "junit":
			out = append(out, f)
		}
	}
	if len(out) == 0 {
		out = []string{"json"}
	}
	return out
}

func validateIdentities(active []core.Check, ids *core.IdentityStore) error {
	for _, ch := range active {
		switch ch.ID() {
		case "bola":
			if ids.UserA == nil || ids.UserA.Token == "" || ids.UserB == nil || ids.UserB.Token == "" {
				return fmt.Errorf("identidades incompletas para BOLA: configure CHAMALEON_TOKEN_A/B o CHAMALEON_PASSWORD_A/B (secretos solo por entorno)")
			}
		case "auth":
			if ids.UserA == nil || ids.UserA.Token == "" {
				return fmt.Errorf("identidad A incompleta para auth: configure CHAMALEON_TOKEN_A o CHAMALEON_PASSWORD_A")
			}
		}
	}
	return nil
}

func needsResources(active []core.Check) bool {
	for _, ch := range active {
		if ch.ID() == "bola" {
			return true
		}
	}
	return false
}

func severityRank(s core.Severity) int {
	switch s {
	case core.SeverityCritical:
		return 4
	case core.SeverityHigh:
		return 3
	case core.SeverityMedium:
		return 2
	default:
		return 1
	}
}

func shortHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:8])
}

func toolVersion() string {
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return "0.1.0-dev"
}

func dryRun(opts Options, active []core.Check, formats []string) (int, error) {
	type planCheck struct {
		ID        string `json:"id"`
		OWASP     string `json:"owasp"`
		Intrusive bool   `json:"intrusive"`
	}
	plan := struct {
		Mode             string      `json:"mode"`
		Target           string      `json:"target"`
		Module           string      `json:"module"`
		Checks           []planCheck `json:"checks"`
		IntrusiveEnabled bool        `json:"intrusive_enabled"`
		Formats          []string    `json:"formats"`
		Output           string      `json:"output"`
		Seed             int64       `json:"seed"`
		Workers          int         `json:"workers"`
		Budgets          struct {
			MaxRequests int64   `json:"max_requests"`
			MaxDuration string  `json:"max_duration"`
			RateRPS     float64 `json:"rate_rps"`
		} `json:"budgets"`
		Scope struct {
			AllowedHosts []string `json:"allowed_hosts"`
			AllowedCIDRs []string `json:"allowed_cidrs"`
		} `json:"scope"`
	}{
		Mode: "dry-run", Target: opts.Target, Module: opts.Module,
		IntrusiveEnabled: opts.Intrusive, Formats: formats, Output: opts.Output,
		Seed: opts.Seed, Workers: opts.Workers,
	}
	plan.Budgets.MaxRequests = opts.MaxRequests
	plan.Budgets.MaxDuration = opts.MaxDuration.String()
	plan.Budgets.RateRPS = opts.RateRPS
	plan.Scope.AllowedHosts = []string{"127.0.0.1", "localhost", "::1"}
	plan.Scope.AllowedCIDRs = opts.AllowCIDRs
	for _, ch := range active {
		plan.Checks = append(plan.Checks, planCheck{ch.ID(), ch.OWASP(), ch.Intrusive()})
	}
	b, _ := json.MarshalIndent(plan, "", "  ")
	fmt.Println(string(b)) // stdout = datos (R9); sin DNS ni red
	return 0, nil
}

func loadBaselineKeys(path string) (map[string]bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var vd report.ViewData
	if err := json.Unmarshal(b, &vd); err != nil {
		return nil, err
	}
	keys := map[string]bool{}
	for _, f := range vd.Findings {
		keys[f.DedupKey()] = true
	}
	return keys, nil
}

func Run(ctx context.Context, opts Options) (int, error) {
	started := time.Now()
	if opts.Output == "" {
		opts.Output = "reports"
	}
	if opts.Format == "" {
		opts.Format = "json"
	}
	if opts.Seed == 0 {
		opts.Seed = 1
	}
	if opts.Workers <= 0 {
		opts.Workers = 4
	}
	if opts.FailOn == "" {
		opts.FailOn = "low"
	}
	if opts.MaxDuration > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, opts.MaxDuration)
		defer cancel()
	}
	scope := safeguards.DefaultLabScope()
	for _, c := range opts.AllowCIDRs {
		if err := scope.AllowCIDR(c); err != nil {
			return 2, fmt.Errorf("scope: %w", err)
		}
	}
	for _, h := range opts.AllowHosts {
		if err := scope.AllowHost(h); err != nil {
			return 2, fmt.Errorf("scope: %w", err)
		}
	}
	active := activeChecks(opts.Module, opts.Intrusive)
	formats := parseFormats(opts.Format)
	if opts.DryRun {
		return dryRun(opts, active, formats)
	}
	if len(active) == 0 {
		return 2, fmt.Errorf("el módulo %q no tiene checks activos: BOLA y auth son intrusivos y requieren --intrusive", opts.Module)
	}
	tcfg := transport.DefaultConfig(opts.Seed)
	if opts.RateRPS > 0 {
		tcfg.RateRPS = opts.RateRPS
	}
	if opts.MaxRequests > 0 {
		tcfg.MaxRequests = opts.MaxRequests
	}
	client, err := transport.NewClient(ctx, opts.Target, scope, tcfg)
	if err != nil {
		return 2, fmt.Errorf("transporte: %w", err)
	}
	endpoints, err := discovery.Load(ctx, opts.Spec, client)
	if err != nil {
		return 2, fmt.Errorf("descubrimiento: %w", err)
	}
	// Huella determinista de la superficie descubierta: distingue targets/spec
	// aunque compartan URL, y valida que un resume use el mismo alcance.
	epKeys := make([]string, 0, len(endpoints))
	for _, ep := range endpoints {
		epKeys = append(epKeys, ep.Method+" "+ep.Path)
	}
	sort.Strings(epKeys)
	epHash := shortHash(strings.Join(epKeys, "\n"))

	ids, err := config.LoadIdentities(ctx, opts.UserA, opts.UserB, client)
	if err != nil {
		return 2, fmt.Errorf("identidades: %w", err)
	}
	if err := validateIdentities(active, ids); err != nil {
		return 2, err
	}
	if needsResources(active) && len(ids.Resources) == 0 {
		if err := discovery.HarvestBooks(ctx, client, ids); err != nil {
			fmt.Fprintf(os.Stderr, "[warn] cosecha de identificadores: %v\n", err)
		}
		if len(ids.ResourceByOwner(core.RoleUserB)) == 0 {
			return 2, fmt.Errorf("BOLA requiere recursos del usuario B: defina CHAMALEON_BOOK_B o exponga GET /books/v1")
		}
	}
	ndjsonPath := filepath.Join(opts.Output, "findings.ndjson")
	cpPath := filepath.Join(opts.Output, "checkpoint.json")
	completed := map[string]bool{}
	if opts.Resume {
		cp, err := loadCheckpoint(cpPath)
		if err != nil {
			return 2, fmt.Errorf("resume: %w", err)
		}
		if cp.Seed != opts.Seed {
			return 2, fmt.Errorf("resume: seed distinta (%d vs %d); use la misma seed", cp.Seed, opts.Seed)
		}
		if cp.Target != "" && cp.Target != opts.Target {
			return 2, fmt.Errorf("resume: target distinto (%s vs %s)", cp.Target, opts.Target)
		}
		if cp.Module != "" && cp.Module != opts.Module {
			return 2, fmt.Errorf("resume: módulo distinto (%s vs %s)", cp.Module, opts.Module)
		}
		if cp.SpecHash != "" && cp.SpecHash != epHash {
			return 2, fmt.Errorf("resume: superficie de endpoints distinta; use el mismo target/spec")
		}
		for _, k := range cp.Completed {
			completed[k] = true
		}
	} else {
		_ = os.Remove(ndjsonPath)
		_ = os.Remove(cpPath)
	}
	sink, err := evidence.NewSink(ndjsonPath)
	if err != nil {
		return 2, fmt.Errorf("evidencia: %w", err)
	}
	rem, err := remediation.NewGenerator()
	if err != nil {
		return 2, fmt.Errorf("contramedidas: %w", err)
	}
	// R10: scanID determinista (sin reloj) e incluye la superficie descubierta.
	scanID := shortHash(fmt.Sprintf("%s|%d|%s|%s|%s", opts.Target, opts.Seed, opts.Module, remediation.RulesetVersion, epHash))
	var jobs []job
	now := time.Now()
	for _, ep := range endpoints {
		for _, ch := range active {
			key := ch.ID() + "|" + ep.Method + "|" + ep.Path
			if completed[key] {
				continue
			}
			jobs = append(jobs, job{key: key, ep: ep, ch: ch, enqueued: now})
		}
	}
	fmt.Fprintf(os.Stderr, "[scan] objetivo=%s checks=%d jobs=%d workers=%d intrusivo=%v\n",
		opts.Target, len(active), len(jobs), opts.Workers, opts.Intrusive)
	runCtx, runCancel := context.WithCancel(ctx)
	defer runCancel()
	results := executeJobs(runCtx, jobs, opts.Workers, client, ids)

	// chosen: conjunto canónico. Para variantes scan-wide (headers/cors) conserva
	// el endpoint determinista (menor Method+Path), no el primero que termina.
	chosen := map[string]core.Finding{}
	if opts.Resume {
		if prior, rerr := evidence.ReadFindings(ndjsonPath); rerr == nil {
			for _, f := range prior {
				chosen[f.DedupKey()] = f
			}
		}
	}
	var queueSamples, runSamples []float64
	budgetHit := false
	for res := range results {
		if res.err != nil {
			if errors.Is(res.err, transport.ErrBudgetExceeded) {
				if !budgetHit {
					fmt.Fprintln(os.Stderr, "[scan] presupuesto de peticiones alcanzado; deteniendo")
					budgetHit = true
				}
				runCancel()
				continue
			}
			if runCtx.Err() == nil {
				fmt.Fprintf(os.Stderr, "[warn] check %s en %s: %v\n", res.job.ch.ID(), res.job.ep.Path, res.err)
			}
			continue
		}
		completed[res.job.key] = true
		queueSamples = append(queueSamples, float64(res.queueWait.Microseconds())/1000.0)
		runSamples = append(runSamples, float64(res.runTime.Microseconds())/1000.0)
		for _, f := range res.findings {
			key := f.DedupKey()
			f.ScanID = scanID
			f.ID = shortHash(key)
			f.Intrusive = res.job.ch.Intrusive()
			if err := rem.Generate(&f); err != nil {
				fmt.Fprintf(os.Stderr, "[warn] contramedida %s: %v\n", f.CheckID, err)
			}
			// Append crash-safe durante la corrida (R5); la compacción final deduplica.
			if err := sink.Write(runCtx, f); err != nil {
				return 2, fmt.Errorf("evidencia: %w", err)
			}
			if prev, ok := chosen[key]; !ok || endpointLess(f.Endpoint, prev.Endpoint) {
				chosen[key] = f
			}
		}
	}
	_ = sink.Flush()
	_ = sink.Close()

	// Compacción canónica: conjunto determinista y ordenado (R10/R12).
	findings := make([]core.Finding, 0, len(chosen))
	for _, f := range chosen {
		findings = append(findings, f)
	}
	sort.Slice(findings, func(i, j int) bool {
		if findings[i].DedupKey() != findings[j].DedupKey() {
			return findings[i].DedupKey() < findings[j].DedupKey()
		}
		return findings[i].ID < findings[j].ID
	})
	if err := evidence.WriteNDJSON(ndjsonPath, findings); err != nil {
		return 2, fmt.Errorf("evidencia canónica: %w", err)
	}
	// R2: el reporte se arma LEYENDO el NDJSON canónico.
	findings, err = evidence.ReadFindings(ndjsonPath)
	if err != nil {
		return 2, fmt.Errorf("lectura de evidencia: %w", err)
	}
	if opts.Baseline != "" {
		known, err := loadBaselineKeys(opts.Baseline)
		if err != nil {
			return 2, fmt.Errorf("baseline: %w", err)
		}
		for i := range findings {
			if known[findings[i].DedupKey()] {
				findings[i].Known = true
			}
		}
	}
	newCount := 0
	for _, f := range findings {
		if !f.Known {
			newCount++
		}
	}
	qp50, qp95, qp99 := metrics.Summarize(queueSamples)
	rp50, rp95, rp99 := metrics.Summarize(runSamples)
	st := client.Stats()

	partial := budgetHit
	partialReason := ""
	if budgetHit {
		partialReason = "presupuesto de peticiones alcanzado"
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		partial = true
		if partialReason == "" {
			partialReason = "duración máxima alcanzada"
		}
	}
	if partial {
		fmt.Fprintf(os.Stderr, "[scan] ADVERTENCIA: escaneo PARCIAL (%s); no cubre toda la superficie\n", partialReason)
	}
	allowedHosts := make([]string, 0, len(scope.AllowedHosts))
	for h := range scope.AllowedHosts {
		allowedHosts = append(allowedHosts, h)
	}
	sort.Strings(allowedHosts)

	meta := report.Meta{
		Tool: "Chameleon", ToolVersion: toolVersion(), RulesetVersion: remediation.RulesetVersion,
		RunID:  shortHash(fmt.Sprintf("%s|%d", opts.Target, started.UnixNano())),
		Target: opts.Target, StartedAt: started, FinishedAt: time.Now(),
		AcceptanceStamp: opts.Acceptance, Seed: opts.Seed, Intrusive: opts.Intrusive,
		AllowedCIDRs: opts.AllowCIDRs, AllowedHosts: allowedHosts,
		Partial: partial, PartialReason: partialReason, GoVersion: goVersion(),
		Metrics: &report.Metrics{
			Jobs: len(jobs), Findings: len(findings), NewFindings: newCount,
			QueueWaitP50Ms: qp50, QueueWaitP95Ms: qp95, QueueWaitP99Ms: qp99,
			CheckRunP50Ms: rp50, CheckRunP95Ms: rp95, CheckRunP99Ms: rp99,
			Requests: st.Requests, Attempts: st.Attempts, Retries: st.Retries, BreakerRejects: st.BreakerRejects,
		},
	}
	artifacts := []string{"findings.ndjson"}
	for _, f := range formats {
		var werr error
		switch f {
		case "json":
			werr = report.WriteJSON(opts.Output, meta, findings)
			artifacts = append(artifacts, "findings.json")
		case "html":
			werr = report.WriteHTML(opts.Output, meta, findings)
			artifacts = append(artifacts, "report.html")
		case "sarif":
			werr = report.WriteSARIF(opts.Output, meta, findings)
			artifacts = append(artifacts, "report.sarif")
		case "junit":
			werr = report.WriteJUnit(opts.Output, meta, findings)
			artifacts = append(artifacts, "report.junit.xml")
		}
		if werr != nil {
			return 2, fmt.Errorf("reporte %s: %w", f, werr)
		}
	}
	if err := report.WriteManifest(opts.Output, artifacts...); err != nil {
		return 2, fmt.Errorf("manifest: %w", err)
	}
	cp := checkpoint{Seed: opts.Seed, Target: opts.Target, Module: opts.Module, SpecHash: epHash, UpdatedAt: time.Now()}
	for k := range completed {
		cp.Completed = append(cp.Completed, k)
	}
	if err := writeCheckpoint(cpPath, cp); err != nil {
		return 2, fmt.Errorf("checkpoint: %w", err)
	}
	code := 0
	if opts.FailOn != "none" {
		threshold := severityRank(core.Severity(opts.FailOn))
		for _, f := range findings {
			if !f.Known && severityRank(f.Severity) >= threshold {
				code = 1
				break
			}
		}
	}
	summary, _ := json.Marshal(map[string]any{"findings": len(findings), "new": newCount, "partial": partial, "exit_code": code, "output": opts.Output})
	fmt.Println(string(summary))
	return code, nil
}

// endpointLess ordena endpoints para elegir el representante determinista.
func endpointLess(a, b core.Endpoint) bool {
	if a.Method != b.Method {
		return a.Method < b.Method
	}
	return a.Path < b.Path
}

// goVersion registra el toolchain en el meta (reproducibilidad del entorno).
func goVersion() string {
	if bi, ok := debug.ReadBuildInfo(); ok && bi.GoVersion != "" {
		return bi.GoVersion
	}
	return "unknown"
}
```

---

### `internal/engine/runner_test.go`
*Language: `go` | Tokens: ~1,454 | Lines: 194*

```go
package engine

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/labtarget"
)

type stubCheck struct{ fn func() }

func (stubCheck) ID() string      { return "stub" }
func (stubCheck) OWASP() string   { return "TEST" }
func (stubCheck) Intrusive() bool { return false }
func (s stubCheck) Run(ctx context.Context, api core.TargetClient, ep core.Endpoint, ids *core.IdentityStore) ([]core.Finding, error) {
	s.fn()
	return nil, nil
}

// R1: 10.000 jobs, goroutines vivas ≤ workers + margen fijo.
func TestWorkerPoolGoroutineBound(t *testing.T) {
	base := int64(runtime.NumGoroutine())
	var maxSeen int64
	ch := stubCheck{fn: func() {
		time.Sleep(20 * time.Microsecond)
		n := int64(runtime.NumGoroutine())
		for {
			old := atomic.LoadInt64(&maxSeen)
			if n <= old || atomic.CompareAndSwapInt64(&maxSeen, old, n) {
				break
			}
		}
	}}
	jobs := make([]job, 10000)
	for i := range jobs {
		jobs[i] = job{key: "k", ep: core.Endpoint{Method: "GET", Path: "/x"}, ch: ch, enqueued: time.Now()}
	}
	results := executeJobs(context.Background(), jobs, 4, nil, nil)
	count := 0
	for range results {
		count++
	}
	if count != 10000 {
		t.Fatalf("se perdieron jobs: %d", count)
	}
	if maxSeen > base+4+8 {
		t.Fatalf("goroutines sin cota: base=%d max=%d", base, maxSeen)
	}
}

func labOpts(t *testing.T, srvURL, dir string) Options {
	t.Setenv("CHAMALEON_PASSWORD_A", "pass_a")
	t.Setenv("CHAMALEON_PASSWORD_B", "pass_b")
	return Options{
		Target: srvURL, Module: "all", Output: dir, Format: "json",
		UserA: "user_a", UserB: "user_b", Seed: 7, Intrusive: true,
		MaxRequests: 500, RateRPS: 1000, Workers: 4, Acceptance: time.Now(),
	}
}

func TestDryRunNoNetwork(t *testing.T) {
	var hits int32
	real := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
	}))
	defer real.Close()
	code, err := Run(context.Background(), Options{Target: real.URL, Module: "all", DryRun: true, Output: t.TempDir()})
	if err != nil || code != 0 {
		t.Fatalf("dry-run: code=%d err=%v", code, err)
	}
	if atomic.LoadInt32(&hits) != 0 {
		t.Fatal("dry-run no debe tocar la red")
	}
}

func TestBudgetStopsScan(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(labtarget.NewMux(true))
	defer srv.Close()
	wrapped := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		srv.Config.Handler.ServeHTTP(w, r)
	}))
	defer wrapped.Close()
	opts := Options{Target: wrapped.URL, Module: "misconfig", Output: t.TempDir(), Seed: 1, MaxRequests: 3, RateRPS: 1000, Acceptance: time.Now()}
	_, err := Run(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if atomic.LoadInt32(&hits) > 3 {
		t.Fatalf("presupuesto violado: %d requests", hits)
	}
}

func TestResumeNoDuplicates(t *testing.T) {
	srv := httptest.NewServer(labtarget.NewMux(true))
	defer srv.Close()
	dir := t.TempDir()
	opts := labOpts(t, srv.URL, dir)
	if _, err := Run(context.Background(), opts); err != nil {
		t.Fatal(err)
	}
	count := func() int {
		f, err := os.Open(filepath.Join(dir, "findings.ndjson"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		n := 0
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			n++
		}
		return n
	}
	first := count()
	opts.Resume = true
	if _, err := Run(context.Background(), opts); err != nil {
		t.Fatal(err)
	}
	if count() != first {
		t.Fatal("resume no debe duplicar hallazgos (R5)")
	}
}

func TestDeterministicIDs(t *testing.T) {
	srv := httptest.NewServer(labtarget.NewMux(true))
	defer srv.Close()
	ids := func(dir string) map[string]bool {
		opts := labOpts(t, srv.URL, dir)
		if _, err := Run(context.Background(), opts); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(filepath.Join(dir, "findings.json"))
		var vd struct {
			Findings []core.Finding `json:"findings"`
		}
		if err := json.Unmarshal(b, &vd); err != nil {
			t.Fatal(err)
		}
		m := map[string]bool{}
		for _, f := range vd.Findings {
			m[f.ID] = true
		}
		return m
	}
	a, b := ids(t.TempDir()), ids(t.TempDir())
	if len(a) == 0 || len(a) != len(b) {
		t.Fatal("IDs deben ser deterministas entre corridas (R10)")
	}
	for k := range a {
		if !b[k] {
			t.Fatalf("ID no determinista: %s", k)
		}
	}
}

func TestShutdownWritesCheckpoint(t *testing.T) {
	srv := httptest.NewServer(labtarget.NewMux(true))
	defer srv.Close()
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancelado antes de empezar ⇒ drenaje limpio
	opts := Options{Target: srv.URL, Module: "misconfig", Output: dir, Seed: 1, Acceptance: time.Now()}
	code, err := Run(ctx, opts)
	if err != nil || code != 0 {
		t.Fatalf("shutdown limpio: code=%d err=%v", code, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "checkpoint.json")); err != nil {
		t.Fatal("el apagado ordenado debe escribir checkpoint (R4/R5)")
	}
}

func TestFailOnNone(t *testing.T) {
	srv := httptest.NewServer(labtarget.NewMux(true))
	defer srv.Close()
	opts := labOpts(t, srv.URL, t.TempDir())
	opts.FailOn = "none"
	code, err := Run(context.Background(), opts)
	if err != nil || code != 0 {
		t.Fatal("--fail-on none debe dar exit 0 aunque haya hallazgos")
	}
}
```

---

### `internal/discovery/discovery.go`
*Language: `go` | Tokens: ~1,805 | Lines: 252*

```go
package discovery

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/chamaleon/audit-tool/internal/core"
)

const maxSpecBytes = 8 << 20
const maxJSONDepth = 32

var destructivePaths = map[string]bool{"/createdb": true}

// Load: spec puede ser ruta local o URL http(s). La URL se pide vía TargetClient,
// de modo que el scope y los presupuestos se aplican también al descubrimiento.
func Load(ctx context.Context, specPath string, api core.TargetClient) ([]core.Endpoint, error) {
	if specPath != "" {
		var data []byte
		var err error
		if strings.HasPrefix(specPath, "http://") || strings.HasPrefix(specPath, "https://") {
			data, err = fetchSpec(ctx, api, specPath)
		} else {
			data, err = os.ReadFile(specPath)
		}
		if err != nil {
			return nil, fmt.Errorf("lectura de spec OpenAPI: %w", err)
		}
		return ParseOpenAPI(data)
	}
	return DefaultLabEndpoints(), nil
}

func fetchSpec(ctx context.Context, api core.TargetClient, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := api.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("spec respondió %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxSpecBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxSpecBytes {
		return nil, fmt.Errorf("spec excede %d bytes", maxSpecBytes)
	}
	return data, nil
}

// DefaultLabEndpoints: perfil VAmPI + candidatos de wordlist acotada (T1595.003).
func DefaultLabEndpoints() []core.Endpoint {
	return []core.Endpoint{
		{Method: "GET", Path: "/books/v1/{book_title}", Params: []string{"book_title"}, Source: "lab-profile"},
		{Method: "GET", Path: "/books/v1", Source: "lab-profile"},
		{Method: "GET", Path: "/users/v1/me", Source: "lab-profile"},
		{Method: "GET", Path: "/me", Source: "lab-profile"},
		{Method: "POST", Path: "/users/v1/login", Source: "lab-profile"},
		{Method: "GET", Path: "/users/v1/_debug", Source: "lab-profile"},
		{Method: "GET", Path: "/openapi.json", Source: "wordlist"},
		{Method: "GET", Path: "/swagger.json", Source: "wordlist"},
		{Method: "GET", Path: "/.env", Source: "wordlist"},
	}
}

// guardJSON: parser defensivo (R2) — límite de profundidad y tamaño antes de Unmarshal.
func guardJSON(data []byte) error {
	if len(data) > maxSpecBytes {
		return fmt.Errorf("spec excede %d bytes", maxSpecBytes)
	}
	depth := 0
	inStr, esc := false, false
	for _, b := range data {
		if inStr {
			switch {
			case esc:
				esc = false
			case b == '\\':
				esc = true
			case b == '"':
				inStr = false
			}
			continue
		}
		switch b {
		case '"':
			inStr = true
		case '{', '[':
			depth++
			if depth > maxJSONDepth {
				return errors.New("profundidad JSON excedida (parser defensivo)")
			}
		case '}', ']':
			depth--
		}
	}
	return nil
}

func ParseOpenAPI(data []byte) ([]core.Endpoint, error) {
	if err := guardJSON(data); err != nil {
		return nil, err
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("JSON inválido en especificación OpenAPI: %w", err)
	}
	pathsRaw, ok := doc["paths"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("la especificación no contiene paths")
	}
	methodSet := map[string]bool{"get": true, "post": true, "put": true, "delete": true, "patch": true, "head": true, "options": true}
	var endpoints []core.Endpoint
	for path, itemRaw := range pathsRaw {
		if destructivePaths[path] {
			continue
		}
		item, ok := itemRaw.(map[string]any)
		if !ok {
			continue
		}
		commonParams := extractParameters(item["parameters"])
		for methodRaw, opRaw := range item {
			method := strings.ToLower(methodRaw)
			if !methodSet[method] {
				continue
			}
			params := append([]string{}, commonParams...)
			if op, ok := opRaw.(map[string]any); ok {
				params = append(params, extractParameters(op["parameters"])...)
			}
			endpoints = append(endpoints, core.Endpoint{
				Method: strings.ToUpper(method), Path: path,
				Params: dedupe(params), Source: "openapi",
			})
		}
	}
	if len(endpoints) == 0 {
		return nil, fmt.Errorf("no se encontraron endpoints en la especificación")
	}
	return endpoints, nil
}

// HarvestBooks: cosecha ACTIVA de identificadores desde la respuesta JSON de la
// API (OBS-2: sondeo activo T1595.003; recolección T1213 si son datos ajenos).
func HarvestBooks(ctx context.Context, api core.TargetClient, ids *core.IdentityStore) error {
	if ids == nil || ids.UserA == nil || ids.UserA.Token == "" {
		return nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(api.BaseURL(), "/")+"/books/v1", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+ids.UserA.Token)
	resp, err := api.Do(ctx, req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	type bookItem struct {
		BookTitle string `json:"book_title"`
		Owner     string `json:"owner"` // labtarget
		User      string `json:"user"`  // VAmPI
	}
	var doc struct {
		Lower []bookItem `json:"books"`
		Upper []bookItem `json:"Books"`
	}
	if json.Unmarshal(body, &doc) != nil {
		return nil
	}
	for _, b := range append(doc.Lower, doc.Upper...) {
		if b.BookTitle == "" {
			continue
		}
		owner := b.Owner
		if owner == "" {
			owner = b.User
		}
		dup := false
		for _, r := range ids.Resources {
			if r.Value == b.BookTitle {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		role := core.RoleUserB
		if owner == ids.UserA.Username {
			role = core.RoleUserA
		}
		if owner == "" && ids.UserB != nil {
			owner = ids.UserB.Username // sin metadato de dueño: se asume el segundo usuario
		}
		ids.Resources = append(ids.Resources, core.Resource{Owner: role, OwnerUsername: owner, Name: "book", Value: b.BookTitle, SensitiveMarker: "secret"})
	}
	return nil
}

func extractParameters(raw any) []string {
	arr, ok := raw.([]any)
	if !ok {
		return nil
	}
	var out []string
	for _, pRaw := range arr {
		p, ok := pRaw.(map[string]any)
		if !ok {
			continue
		}
		in, _ := p["in"].(string)
		name, _ := p["name"].(string)
		if in == "path" && name != "" {
			out = append(out, name)
		}
	}
	return out
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, v := range in {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}
```

---

### `internal/discovery/discovery_test.go`
*Language: `go` | Tokens: ~615 | Lines: 69*

```go
package discovery

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/safeguards"
	"github.com/chamaleon/audit-tool/internal/transport"
)

func TestParseOpenAPIParams(t *testing.T) {
	spec := `{"paths":{"/books/v1/{book_title}":{"get":{"parameters":[{"in":"path","name":"book_title"}]}}}}`
	eps, err := ParseOpenAPI([]byte(spec))
	if err != nil || len(eps) != 1 {
		t.Fatalf("parse: %v (%d endpoints)", err, len(eps))
	}
	if eps[0].Params[0] != "book_title" {
		t.Fatal("parámetro de path no extraído")
	}
}

func TestSpecViaURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"paths":{"/users/v1/me":{"get":{}}}}`))
	}))
	defer srv.Close()
	c, err := transport.NewClient(context.Background(), srv.URL, safeguards.DefaultLabScope(), transport.DefaultConfig(1))
	if err != nil {
		t.Fatal(err)
	}
	eps, err := Load(context.Background(), srv.URL+"/openapi.json", c)
	if err != nil || len(eps) != 1 {
		t.Fatalf("spec por URL debe funcionar (B-09): %v", err)
	}
}

func TestDepthGuard(t *testing.T) {
	deep := strings.Repeat("[", maxJSONDepth+5) + strings.Repeat("]", maxJSONDepth+5)
	if _, err := ParseOpenAPI([]byte(deep)); err == nil {
		t.Fatal("profundidad excesiva debe rechazarse")
	}
}

func TestHarvestBooks(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"books":[{"book_title":"bookA","owner":"user_a"},{"book_title":"bookB","owner":"user_b"}]}`))
	}))
	defer srv.Close()
	c, _ := transport.NewClient(context.Background(), srv.URL, safeguards.DefaultLabScope(), transport.DefaultConfig(1))
	ids := &core.IdentityStore{UserA: &core.Identity{Role: core.RoleUserA, Username: "user_a", Token: "t"}}
	if err := HarvestBooks(context.Background(), c, ids); err != nil {
		t.Fatal(err)
	}
	if len(ids.Resources) != 2 || len(ids.ResourceByOwner(core.RoleUserB)) != 1 {
		t.Fatal("cosecha de IDs debe asignar dueños correctamente")
	}
}

func FuzzParseOpenAPI(f *testing.F) {
	f.Add([]byte(`{"paths":{}}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		_, _ = ParseOpenAPI(b) // no debe paniquear
	})
}
```

---

### `internal/discovery/vampi_test.go`
*Language: `go` | Tokens: ~647 | Lines: 67*

```go
package discovery

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/safeguards"
	"github.com/chamaleon/audit-tool/internal/transport"
)

func TestHarvestVAmPIFormat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"Books":[{"book_title":"bookTitle7","user":"name2"},{"book_title":"bookTitle3","user":"name1"}]}`))
	}))
	defer srv.Close()
	c, _ := transport.NewClient(context.Background(), srv.URL, safeguards.DefaultLabScope(), transport.DefaultConfig(1))
	ids := &core.IdentityStore{UserA: &core.Identity{Role: core.RoleUserA, Username: "name1", Token: "t"}}
	if err := HarvestBooks(context.Background(), c, ids); err != nil {
		t.Fatal(err)
	}
	if len(ids.Resources) != 2 || len(ids.ResourceByOwner(core.RoleUserB)) != 1 {
		t.Fatalf("cosecha VAmPI incorrecta: %+v", ids.Resources)
	}
}

func TestHarvestVAmPIRecordsRealOwner(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"Books":[{"book_title":"bookTitle7","user":"name2"},{"book_title":"bookTitle3","user":"name1"},{"book_title":"bookTitle9","user":"admin"}]}`))
	}))
	defer srv.Close()
	c, _ := transport.NewClient(context.Background(), srv.URL, safeguards.DefaultLabScope(), transport.DefaultConfig(1))
	ids := &core.IdentityStore{
		UserA: &core.Identity{Role: core.RoleUserA, Username: "name1", Token: "t"},
		UserB: &core.Identity{Role: core.RoleUserB, Username: "name2", Token: "t2"},
	}
	if err := HarvestBooks(context.Background(), c, ids); err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, r := range ids.Resources {
		owners[r.Value] = r.OwnerUsername
	}
	for book, want := range map[string]string{"bookTitle3": "name1", "bookTitle7": "name2", "bookTitle9": "admin"} {
		if owners[book] != want {
			t.Fatalf("dueño de %s = %q, esperado %q", book, owners[book], want)
		}
	}
}

func TestCreatedbExcluded(t *testing.T) {
	eps, err := ParseOpenAPI([]byte(`{"paths":{"/createdb":{"get":{}},"/me":{"get":{}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, ep := range eps {
		if ep.Path == "/createdb" {
			t.Fatal("/createdb es destructivo y NO debe sondearse")
		}
	}
	if len(eps) != 1 {
		t.Fatalf("esperado solo /me, got %d", len(eps))
	}
}
```

---

### `internal/core/contracts.go`
*Language: `go` | Tokens: ~429 | Lines: 73*

```go
package core

import (
	"context"
	"net/http"
	"time"
)

// TargetClient: patrón Proxy. Encapsula red, scope, rate limit, reintentos,
// breaker y presupuestos. Ningún check reimplementa la red (R7).
type TargetClient interface {
	Do(ctx context.Context, req *http.Request) (*http.Response, error)
	BaseURL() string
	MaxBodyBytes() int64
}

// Check: patrón Strategy. Agregar un check no toca el engine (R7).
type Check interface {
	ID() string
	OWASP() string
	Intrusive() bool
	Run(ctx context.Context, api TargetClient, ep Endpoint, ids *IdentityStore) ([]Finding, error)
}

// Suite: patrón Composite.
type Suite interface {
	Checks() []Check
}

// Redactor: componente compartido de redacción (R8).
type Redactor interface {
	RedactBody(body []byte) []byte
	RedactHeader(name, value string) string
}

type IdentityStore struct {
	UserA     *Identity
	UserB     *Identity
	Anon      *Identity
	Forged    *Identity
	Resources []Resource
}

func (s *IdentityStore) ResourceByOwner(owner Role) []Resource {
	var out []Resource
	for _, r := range s.Resources {
		if r.Owner == owner {
			out = append(out, r)
		}
	}
	return out
}

type FindingSink interface {
	Write(ctx context.Context, f Finding) error
	Flush() error
	Close() error
}

type RemediationGenerator interface {
	Generate(f *Finding) error
}

type Clock interface {
	Now() time.Time
	Since(t time.Time) time.Duration
}

type RealClock struct{}

func (RealClock) Now() time.Time                  { return time.Now() }
func (RealClock) Since(t time.Time) time.Duration { return time.Since(t) }
```

---

### `internal/core/types.go`
*Language: `go` | Tokens: ~684 | Lines: 95*

```go
package core

import "time"

type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
	SeverityLow      Severity = "low"
)

type Confidence string

const (
	ConfidenceHigh   Confidence = "high"
	ConfidenceMedium Confidence = "medium"
	ConfidenceLow    Confidence = "low"
)

type Role string

const (
	RoleUserA  Role = "userA"
	RoleUserB  Role = "userB"
	RoleAnon   Role = "anonymous"
	RoleForged Role = "forged"
)

type Identity struct {
	Role     Role
	Username string
	Token    string
}

type Endpoint struct {
	Method string
	Path   string
	Params []string
	Source string
}

type Resource struct {
	Owner           Role
	OwnerUsername   string
	Name            string
	Value           string
	SensitiveMarker string
}

// Evidence: Label/Role implementan la trazabilidad baseline/attack/control (OBS-1, R12).
type Evidence struct {
	Label       string `json:"label,omitempty"`
	Role        string `json:"role,omitempty"`
	RequestRaw  string `json:"request"`
	ResponseRaw string `json:"response"`
	StatusCode  int    `json:"status_code"`
	BodyHash    string `json:"body_sha256"`
	Truncated   bool   `json:"truncated"`
}

type Finding struct {
	ID          string     `json:"id"`
	ScanID      string     `json:"scan_id"`
	CheckID     string     `json:"check_id"`
	Variant     string     `json:"variant,omitempty"`
	OWASP       string     `json:"owasp"`
	CWE         []string   `json:"cwe"`
	MITRE       []string   `json:"mitre_attck"`
	Severity    Severity   `json:"severity"`
	Confidence  Confidence `json:"confidence"`
	Intrusive   bool       `json:"intrusive"`
	Summary     string     `json:"summary"`
	Endpoint    Endpoint   `json:"endpoint"`
	Resource    string     `json:"resource,omitempty"`
	Evidence    []Evidence `json:"evidence"`
	Remediation string     `json:"remediation"`
	DetectRule  string     `json:"detection_rule"`
	RuleFormat  string     `json:"rule_format"`
	References  []string   `json:"references,omitempty"`
	Known       bool       `json:"known_from_baseline,omitempty"`
	Timestamp   time.Time  `json:"timestamp"`
}

// DedupKey: clave estable, independiente del reloj (R12). Las variantes
// scan-wide (headers/cors) colapsan a un único hallazgo por corrida.
func (f Finding) DedupKey() string {
	switch f.Variant {
	case "headers", "cors":
		return f.CheckID + "|" + f.Variant
	}
	return f.CheckID + "|" + f.Variant + "|" + f.Endpoint.Method + "|" + f.Endpoint.Path + "|" + f.Resource
}
```

---

### `internal/config/identities.go`
*Language: `go` | Tokens: ~845 | Lines: 95*

```go
package config

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/jwt"
)

// LoadIdentities: secretos SOLO por entorno (R8). Nunca por flags.
func LoadIdentities(ctx context.Context, userA, userB string, api core.TargetClient) (*core.IdentityStore, error) {
	tokenA := os.Getenv("CHAMALEON_TOKEN_A")
	tokenB := os.Getenv("CHAMALEON_TOKEN_B")
	passA := os.Getenv("CHAMALEON_PASSWORD_A")
	passB := os.Getenv("CHAMALEON_PASSWORD_B")

	var err error
	if tokenA == "" && passA != "" && userA != "" {
		if tokenA, err = login(ctx, api, userA, passA); err != nil {
			return nil, fmt.Errorf("login userA: %w", err)
		}
	}
	if tokenB == "" && passB != "" && userB != "" {
		if tokenB, err = login(ctx, api, userB, passB); err != nil {
			return nil, fmt.Errorf("login userB: %w", err)
		}
	}

	forgedToken := ""
	if userA != "" {
		if forgedToken, err = jwt.ForgeNone(map[string]any{"username": userA, "sub": userA}); err != nil {
			return nil, fmt.Errorf("forja de token: %w", err)
		}
	}

	ids := &core.IdentityStore{
		UserA:  &core.Identity{Role: core.RoleUserA, Username: userA, Token: tokenA},
		UserB:  &core.Identity{Role: core.RoleUserB, Username: userB, Token: tokenB},
		Anon:   &core.Identity{Role: core.RoleAnon},
		Forged: &core.Identity{Role: core.RoleForged, Username: userA, Token: forgedToken},
	}

	marker := os.Getenv("CHAMALEON_SENSITIVE_MARKER")
	if marker == "" {
		marker = "secret"
	}
	if v := os.Getenv("CHAMALEON_BOOK_A"); v != "" {
		ids.Resources = append(ids.Resources, core.Resource{Owner: core.RoleUserA, OwnerUsername: userA, Name: "book", Value: v, SensitiveMarker: marker})
	}
	if v := os.Getenv("CHAMALEON_BOOK_B"); v != "" {
		ids.Resources = append(ids.Resources, core.Resource{Owner: core.RoleUserB, OwnerUsername: userB, Name: "book", Value: v, SensitiveMarker: marker})
	}
	return ids, nil
}

func login(ctx context.Context, api core.TargetClient, username, password string) (string, error) {
	payload, err := json.Marshal(map[string]string{"username": username, "password": password})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, api.BaseURL()+"/users/v1/login", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := api.Do(ctx, req) // POST: el Proxy NUNCA lo reintenta (R3).
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, api.MaxBodyBytes()))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("status %d en login", resp.StatusCode)
	}
	var out map[string]any
	if err := json.Unmarshal(body, &out); err != nil {
		return "", fmt.Errorf("respuesta de login no es JSON: %w", err)
	}
	for _, k := range []string{"token", "access_token", "jwt", "auth_token"} {
		if s, ok := out[k].(string); ok && s != "" {
			return s, nil
		}
	}
	return "", fmt.Errorf("token no encontrado en respuesta de login")
}
```

---

### `internal/checks/auth.go`
*Language: `go` | Tokens: ~1,802 | Lines: 182*

```go
package checks

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/jwt"
)

type AuthCheck struct{ Red core.Redactor }

func (AuthCheck) ID() string      { return "auth" }
func (AuthCheck) OWASP() string   { return "API2:2023" }
func (AuthCheck) Intrusive() bool { return true }

// weakJWTSecrets: diccionario ACOTADO de claves HS256 débiles comunes.
// Incluye "random" (clave por defecto de VAmPI). Orden fijo => reproducible.
var weakJWTSecrets = []string{"secret", "random", "password", "changeme", "key", "jwt", "123456", "admin"}

func (c AuthCheck) Run(ctx context.Context, api core.TargetClient, ep core.Endpoint, ids *core.IdentityStore) ([]core.Finding, error) {
	if ep.Method == http.MethodPost && ep.Path == "/users/v1/login" {
		return c.loginRate(ctx, api, ep)
	}
	if ep.Method != http.MethodGet || (ep.Path != "/users/v1/me" && ep.Path != "/me") {
		return nil, nil
	}
	if ids == nil || ids.UserA == nil || ids.UserA.Token == "" {
		return nil, nil
	}
	anon, err := doRequest(ctx, api, ep.Method, ep.Path, "", c.Red)
	if err != nil {
		return nil, err
	}
	legit, err := doRequest(ctx, api, ep.Method, ep.Path, ids.UserA.Token, c.Red)
	if err != nil {
		return nil, err
	}
	if legit.Status != http.StatusOK {
		return nil, nil
	}
	if anon.Status != http.StatusUnauthorized && anon.Status != http.StatusForbidden {
		return nil, nil
	}
	anon.Evidence.Label, anon.Evidence.Role = "baseline", "anonymous"
	legit.Evidence.Label, legit.Evidence.Role = "baseline", "userA"

	// Vector 1: alg:none (CWE-347).
	forgedToken := ""
	if ids.Forged != nil {
		forgedToken = ids.Forged.Token
	}
	if forgedToken == "" {
		if forgedToken, err = jwt.ForgeNone(map[string]any{"username": ids.UserA.Username, "sub": ids.UserA.Username}); err != nil {
			return nil, err
		}
	}
	forged, err := doRequest(ctx, api, ep.Method, ep.Path, forgedToken, c.Red)
	if err != nil {
		return nil, err
	}
	if forged.Status == http.StatusOK && c.secondSignal(forged, legit, ids) {
		forged.Evidence.Label, forged.Evidence.Role = "attack", "forged"
		return []core.Finding{{
			CheckID: "auth", Variant: "alg-none",
			OWASP: "API2:2023", CWE: []string{"CWE-347", "CWE-287"},
			MITRE:    []string{"T1606", "T1078"},
			Severity: core.SeverityHigh, Confidence: core.ConfidenceHigh, Intrusive: true,
			Summary:    fmt.Sprintf("Broken Authentication confirmada: %s aceptó un JWT forjado (alg:none) con la identidad de %s; anónimo rechazado", ep.Path, ids.UserA.Username),
			Endpoint:   ep,
			Evidence:   []core.Evidence{anon.Evidence, legit.Evidence, forged.Evidence},
			References: []string{"https://owasp.org/API-Security/editions/2023/en/0xa2-broken-authentication/"},
			Timestamp:  time.Now(),
		}}, nil
	}

	// Vector 2: re-firma con diccionario acotado de claves débiles (CWE-326).
	// Es el fallo real de VAmPI. NO se registra la clave usada (R8).
	payload := map[string]any{
		"sub": ids.UserA.Username, "username": ids.UserA.Username,
		"exp": time.Now().Add(time.Hour).Unix(),
	}
	for _, secret := range weakJWTSecrets {
		tok, err := jwt.SignHS256(payload, secret)
		if err != nil {
			continue
		}
		out, err := doRequest(ctx, api, ep.Method, ep.Path, tok, c.Red)
		if err != nil {
			return nil, err
		}
		if out.Status == http.StatusOK && c.secondSignal(out, legit, ids) {
			out.Evidence.Label, out.Evidence.Role = "attack", "forged"
			return []core.Finding{{
				CheckID: "auth", Variant: "weak-secret",
				OWASP: "API2:2023", CWE: []string{"CWE-347", "CWE-321"},
				MITRE:    []string{"T1606", "T1078"},
				Severity: core.SeverityHigh, Confidence: core.ConfidenceHigh, Intrusive: true,
				Summary:    fmt.Sprintf("Broken Authentication confirmada: %s aceptó un JWT re-firmado con una clave HS256 débil de diccionario, suplantando a %s; anónimo rechazado", ep.Path, ids.UserA.Username),
				Endpoint:   ep,
				Evidence:   []core.Evidence{anon.Evidence, legit.Evidence, out.Evidence},
				References: []string{"https://owasp.org/API-Security/editions/2023/en/0xa2-broken-authentication/", "https://cwe.mitre.org/data/definitions/321.html"},
				Timestamp:  time.Now(),
			}}, nil
		}
	}
	return nil, nil
}

func (AuthCheck) secondSignal(out, legit *outcome, ids *core.IdentityStore) bool {
	return bytes.Equal(out.Body, legit.Body) ||
		(ids.UserA.Username != "" && bytes.Contains(out.Body, []byte(ids.UserA.Username)))
}

// isLoginFailure distingue un intento fallido real. Algunas APIs (VAmPI)
// responden 200 con {"status":"fail"} en lugar de 401; si el 200 trae un
// token o status "success", no es un fallo y no sirve para medir bloqueo.
func isLoginFailure(out *outcome) bool {
	switch out.Status {
	case http.StatusUnauthorized, http.StatusBadRequest, http.StatusUnprocessableEntity:
		return true
	case http.StatusOK:
		var body map[string]any
		if json.Unmarshal(out.Body, &body) == nil {
			for _, k := range []string{"token", "access_token", "auth_token", "jwt"} {
				if s, ok := body[k].(string); ok && s != "" {
					return false
				}
			}
			if s, ok := body["status"].(string); ok && strings.EqualFold(s, "success") {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func (c AuthCheck) loginRate(ctx context.Context, api core.TargetClient, ep core.Endpoint) ([]core.Finding, error) {
	const attempts = 5
	payload := map[string]string{"username": "chamaleon-probe", "password": "probe-wrong-password"}
	var first, last *outcome
	for i := 0; i < attempts; i++ {
		out, err := doRequestJSON(ctx, api, http.MethodPost, ep.Path, "", payload, c.Red)
		if err != nil {
			return nil, err
		}
		if out.Status == http.StatusTooManyRequests || out.Status == http.StatusForbidden {
			return nil, nil
		}
		if out.Status >= http.StatusInternalServerError {
			return nil, nil
		}
		if !isLoginFailure(out) {
			return nil, nil
		}
		if i == 0 {
			first = out
		}
		last = out
	}
	first.Evidence.Label, first.Evidence.Role = "attack", "anonymous"
	last.Evidence.Label, last.Evidence.Role = "attack", "anonymous"
	return []core.Finding{{
		CheckID: "auth", Variant: "login-rate",
		OWASP: "API2:2023", CWE: []string{"CWE-307"},
		MITRE:    []string{"T1110"},
		Severity: core.SeverityMedium, Confidence: core.ConfidenceMedium, Intrusive: true,
		Summary:    fmt.Sprintf("Sin limitación de intentos de login: %d fallos consecutivos en %s sin 429 ni bloqueo (muestra acotada, no destructiva)", attempts, ep.Path),
		Endpoint:   ep,
		Evidence:   []core.Evidence{first.Evidence, last.Evidence},
		References: []string{"https://cwe.mitre.org/data/definitions/307.html"},
		Timestamp:  time.Now(),
	}}, nil
}
```

---

### `internal/checks/bola.go`
*Language: `go` | Tokens: ~1,076 | Lines: 118*

```go
package checks

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/chamaleon/audit-tool/internal/core"
)

type BolaCheck struct{ Red core.Redactor }

func (BolaCheck) ID() string      { return "bola" }
func (BolaCheck) OWASP() string   { return "API1:2023" }
func (BolaCheck) Intrusive() bool { return true }

// ownerFromBody extrae el dueño real declarado por la API (owner/user).
// Evita atribuir la propiedad al usuario equivocado cuando el recurso
// pertenece a un tercero (p. ej. admin) y no al usuario B.
func ownerFromBody(body []byte) string {
	var doc map[string]any
	if json.Unmarshal(body, &doc) != nil {
		return ""
	}
	for _, k := range []string{"owner", "user"} {
		if s, ok := doc[k].(string); ok && s != "" {
			return s
		}
	}
	return ""
}

func (c BolaCheck) Run(ctx context.Context, api core.TargetClient, ep core.Endpoint, ids *core.IdentityStore) ([]core.Finding, error) {
	if ep.Method != http.MethodGet || len(ep.Params) == 0 {
		return nil, nil
	}
	if ids == nil || ids.UserA == nil || ids.UserB == nil {
		return nil, nil
	}
	if ids.UserA.Token == "" || ids.UserB.Token == "" {
		return nil, nil
	}
	resourcesB := ids.ResourceByOwner(core.RoleUserB)
	if len(resourcesB) == 0 {
		return nil, nil
	}
	var findings []core.Finding
	for _, resB := range resourcesB {
		pathB := substitute(ep.Path, ep.Params[0], resB.Value)
		attack, err := doRequest(ctx, api, ep.Method, pathB, ids.UserA.Token, c.Red)
		if err != nil {
			continue
		}
		owner, err := doRequest(ctx, api, ep.Method, pathB, ids.UserB.Token, c.Red)
		if err != nil {
			continue
		}
		anon, err := doRequest(ctx, api, ep.Method, pathB, "", c.Red)
		if err != nil {
			continue
		}
		if attack.Status != http.StatusOK || owner.Status != http.StatusOK {
			continue
		}
		if anon.Status != http.StatusUnauthorized && anon.Status != http.StatusForbidden {
			continue
		}
		// SEGUNDA señal (R12): cuerpo idéntico + marcador sensible. Un 200 solo no basta.
		sameBody := len(attack.Body) > 0 && bytes.Equal(attack.Body, owner.Body)
		marker := resB.SensitiveMarker == "" || bytes.Contains(attack.Body, []byte(resB.SensitiveMarker))
		if !sameBody || !marker {
			continue
		}
		// Dueño real declarado por la respuesta; fallback a metadatos de cosecha.
		realOwner := ownerFromBody(attack.Body)
		if realOwner == "" {
			realOwner = resB.OwnerUsername
		}
		if realOwner == "" {
			realOwner = ids.UserB.Username
		}
		// Si el recurso es del propio atacante, no es BOLA.
		if realOwner == ids.UserA.Username {
			continue
		}
		attack.Evidence.Label, attack.Evidence.Role = "attack", "userA"
		anon.Evidence.Label, anon.Evidence.Role = "control", "anonymous"
		// La segunda petición solo es "dueño" si userB es realmente el dueño.
		baselineLabel, secondSignal := "baseline", "cuerpo idéntico al del dueño"
		if realOwner != ids.UserB.Username {
			baselineLabel, secondSignal = "corroboration", "cuerpo idéntico al de otro usuario no dueño"
		}
		owner.Evidence.Label, owner.Evidence.Role = baselineLabel, "userB"
		findings = append(findings, core.Finding{
			CheckID: "bola",
			OWASP:   "API1:2023", CWE: []string{"CWE-639", "CWE-285"},
			// T1213: recolección de datos de otros usuarios. El descubrimiento de IDs
			// de objeto se mapea en reconocimiento (T1595.003); T1087 (Account
			// Discovery) no aplica a objetos de negocio, solo a cuentas.
			MITRE:    []string{"T1213"},
			Severity: core.SeverityHigh, Confidence: core.ConfidenceHigh,
			Intrusive: true,
			Summary: fmt.Sprintf(
				"BOLA confirmada: el token de %s accedió al recurso %s perteneciente a %s (%s)",
				ids.UserA.Username, resB.Value, realOwner, secondSignal),
			Endpoint:   ep,
			Resource:   resB.Value,
			Evidence:   []core.Evidence{attack.Evidence, owner.Evidence, anon.Evidence},
			References: []string{"https://owasp.org/API-Security/editions/2023/en/0xa1-broken-object-level-authorization/"},
			Timestamp:  time.Now(),
		})
	}
	return findings, nil
}
```

---

### `internal/checks/check_test.go`
*Language: `go` | Tokens: ~3,122 | Lines: 334*

```go
package checks

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/jwt"
	"github.com/chamaleon/audit-tool/internal/safeguards"
	"github.com/chamaleon/audit-tool/internal/transport"
)

func newClientCfg(t *testing.T, base string, cfg transport.Config) core.TargetClient {
	t.Helper()
	c, err := transport.NewClient(context.Background(), base, safeguards.DefaultLabScope(), cfg)
	if err != nil {
		t.Fatalf("transport.NewClient: %v", err)
	}
	return c
}

func newClient(t *testing.T, base string) core.TargetClient {
	return newClientCfg(t, base, transport.DefaultConfig(1))
}

func testIDs(forged string) *core.IdentityStore {
	return &core.IdentityStore{
		UserA:  &core.Identity{Role: core.RoleUserA, Username: "userA", Token: "tokenA"},
		UserB:  &core.Identity{Role: core.RoleUserB, Username: "userB", Token: "tokenB"},
		Anon:   &core.Identity{Role: core.RoleAnon},
		Forged: &core.Identity{Role: core.RoleForged, Username: "userA", Token: forged},
		Resources: []core.Resource{
			{Owner: core.RoleUserA, Value: "bookA", SensitiveMarker: "secret"},
			{Owner: core.RoleUserB, Value: "bookB", SensitiveMarker: "secret"},
		},
	}
}

func bearer(r *http.Request) string {
	return strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
}

// --- BOLA ---

func TestBOLAPositiveAndLabels(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if bearer(r) == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Write([]byte(`{"owner":"userB","secret":"SECRET_bookB"}`))
	}))
	defer srv.Close()
	ep := core.Endpoint{Method: "GET", Path: "/books/v1/{book_title}", Params: []string{"book_title"}}
	fs, err := BolaCheck{}.Run(context.Background(), newClient(t, srv.URL), ep, testIDs(""))
	if err != nil || len(fs) != 1 {
		t.Fatalf("esperado 1 hallazgo BOLA, got %d (err=%v)", len(fs), err)
	}
	if fs[0].Resource != "bookB" || fs[0].Evidence[0].Label != "attack" || fs[0].Evidence[2].Label != "control" {
		t.Fatal("resource/labels de evidencia incorrectos")
	}
}

func TestBOLANegativeForbidden(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch bearer(r) {
		case "":
			w.WriteHeader(http.StatusUnauthorized)
		case "tokenB":
			w.Write([]byte(`{"owner":"userB","secret":"SECRET_bookB"}`))
		default:
			w.WriteHeader(http.StatusForbidden) // API segura: cross-access rechazado
		}
	}))
	defer srv.Close()
	ep := core.Endpoint{Method: "GET", Path: "/books/v1/{book_title}", Params: []string{"book_title"}}
	fs, _ := BolaCheck{}.Run(context.Background(), newClient(t, srv.URL), ep, testIDs(""))
	if len(fs) != 0 {
		t.Fatal("oráculo no debe marcar sobre 403 (caso negativo)")
	}
}

func TestBOLANegativeOwnDataOnly(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch bearer(r) {
		case "":
			w.WriteHeader(http.StatusUnauthorized)
		case "tokenA":
			w.Write([]byte(`{"owner":"userA","secret":"SECRET_A"}`)) // devuelve SU propio recurso
		default:
			w.Write([]byte(`{"owner":"userB","secret":"SECRET_B"}`))
		}
	}))
	defer srv.Close()
	ep := core.Endpoint{Method: "GET", Path: "/books/v1/{book_title}", Params: []string{"book_title"}}
	fs, _ := BolaCheck{}.Run(context.Background(), newClient(t, srv.URL), ep, testIDs(""))
	if len(fs) != 0 {
		t.Fatal("cuerpos distintos ⇒ no es BOLA (segunda señal)")
	}
}

// --- AUTH alg:none ---

func authServer(t *testing.T, acceptForged bool, forged string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := bearer(r)
		if tok == "tokenA" || (acceptForged && tok == forged) {
			w.Write([]byte(`{"username":"userA"}`))
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
}

func TestAuthPositive(t *testing.T) {
	forged, _ := jwt.ForgeNone(map[string]any{"username": "userA"})
	srv := authServer(t, true, forged)
	defer srv.Close()
	ep := core.Endpoint{Method: "GET", Path: "/users/v1/me"}
	fs, err := AuthCheck{}.Run(context.Background(), newClient(t, srv.URL), ep, testIDs(forged))
	if err != nil || len(fs) != 1 || fs[0].Variant != "alg-none" {
		t.Fatalf("esperado hallazgo alg-none, got %d (err=%v)", len(fs), err)
	}
}

func TestAuthNegativeRejectsForged(t *testing.T) {
	forged, _ := jwt.ForgeNone(map[string]any{"username": "userA"})
	srv := authServer(t, false, forged) // API segura: rechaza forjado
	defer srv.Close()
	ep := core.Endpoint{Method: "GET", Path: "/users/v1/me"}
	fs, _ := AuthCheck{}.Run(context.Background(), newClient(t, srv.URL), ep, testIDs(forged))
	if len(fs) != 0 {
		t.Fatal("oráculo no debe marcar si el forjado es rechazado")
	}
}

// --- AUTH login-rate ---

func TestAuthLoginRatePositive(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized) // sin bloqueo nunca
	}))
	defer srv.Close()
	ep := core.Endpoint{Method: "POST", Path: "/users/v1/login"}
	fs, err := AuthCheck{}.Run(context.Background(), newClient(t, srv.URL), ep, nil)
	if err != nil || len(fs) != 1 || fs[0].Variant != "login-rate" {
		t.Fatalf("esperado login-rate, got %d (err=%v)", len(fs), err)
	}
	if fs[0].Confidence != core.ConfidenceMedium {
		t.Fatal("muestra acotada ⇒ confianza media (severidad ≠ confianza)")
	}
}

func TestAuthLoginRatePositive200Failure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"fail","message":"Username or password incorrect."}`)) // estilo VAmPI
	}))
	defer srv.Close()
	ep := core.Endpoint{Method: "POST", Path: "/users/v1/login"}
	fs, err := AuthCheck{}.Run(context.Background(), newClient(t, srv.URL), ep, nil)
	if err != nil || len(fs) != 1 || fs[0].Variant != "login-rate" {
		t.Fatalf("esperado login-rate con 200/fail, got %d (err=%v)", len(fs), err)
	}
}

func TestAuthLoginRateIgnoresSuccessfulLogin(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"auth_token":"token","status":"success"}`))
	}))
	defer srv.Close()
	ep := core.Endpoint{Method: "POST", Path: "/users/v1/login"}
	fs, err := AuthCheck{}.Run(context.Background(), newClient(t, srv.URL), ep, nil)
	if err != nil || len(fs) != 0 {
		t.Fatalf("un login exitoso no debe marcar falta de rate-limit, got %d (err=%v)", len(fs), err)
	}
}

func TestAuthLoginRateNegativeBlocked(t *testing.T) {
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&n, 1) > 3 {
			w.WriteHeader(http.StatusTooManyRequests) // hay rate limiting
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()
	ep := core.Endpoint{Method: "POST", Path: "/users/v1/login"}
	fs, _ := AuthCheck{}.Run(context.Background(), newClient(t, srv.URL), ep, nil)
	if len(fs) != 0 {
		t.Fatal("con 429 no debe marcarse ausencia de bloqueo")
	}
}

// --- MISCONFIG variantes + OBS-2 ---

func runMisconfig(t *testing.T, path string, h http.HandlerFunc) []core.Finding {
	t.Helper()
	srv := httptest.NewServer(h)
	defer srv.Close()
	fs, err := MisconfigCheck{}.Run(context.Background(), newClient(t, srv.URL), core.Endpoint{Method: "GET", Path: path}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return fs
}

func byVariant(fs []core.Finding, v string) *core.Finding {
	for i := range fs {
		if fs[i].Variant == v {
			return &fs[i]
		}
	}
	return nil
}

func TestMisconfigDebugJSONMapping(t *testing.T) {
	fs := runMisconfig(t, "/users/v1/_debug", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"user":"a","password":"x"}]`))
	})
	f := byVariant(fs, "debug-json")
	if f == nil {
		t.Fatal("debe detectar debug-json")
	}
	joined := strings.Join(f.MITRE, ",")
	if !strings.Contains(joined, "T1213") || !strings.Contains(joined, "T1595.003") {
		t.Fatal("OBS-2: debug JSON ⇒ T1595.003 + T1213")
	}
	if strings.Contains(joined, "T1552.001") {
		t.Fatal("OBS-2: secretos en JSON NO son T1552.001")
	}
	if f.Severity != core.SeverityCritical {
		t.Fatal("password expuesta ⇒ critical")
	}
}

func TestMisconfigEnvFileMapping(t *testing.T) {
	fs := runMisconfig(t, "/.env", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("DB_PASSWORD=labpass\nSECRET_KEY=labsecret\n"))
	})
	f := byVariant(fs, "env-file")
	if f == nil {
		t.Fatal("debe detectar env-file")
	}
	if !strings.Contains(strings.Join(f.MITRE, ","), "T1552.001") {
		t.Fatal("OBS-2: archivo descargable SÍ es T1552.001")
	}
}

func TestMisconfigSwaggerNoSecrets(t *testing.T) {
	// Regresión B-08: swagger sin palabras "password/secret" también debe marcarse.
	fs := runMisconfig(t, "/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"swagger":"2.0","paths":{}}`))
	})
	if byVariant(fs, "swagger") == nil {
		t.Fatal("swagger expuesto debe ser hallazgo aunque no filtre secretos")
	}
}

func TestMisconfigHeadersAndCORS(t *testing.T) {
	fs := runMisconfig(t, "/api/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Write([]byte(`{"ok":true}`))
	})
	if byVariant(fs, "headers") == nil || byVariant(fs, "cors") == nil {
		t.Fatal("cabeceras ausentes y CORS * deben ser hallazgos propios")
	}
}

func TestMisconfigNegativeNotFound(t *testing.T) {
	fs := runMisconfig(t, "/users/v1/_debug", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	if len(fs) != 0 {
		t.Fatal("404 ⇒ sin hallazgos")
	}
}

// --- Evidencia: truncamiento, redacción y hash verificable ---

func TestTruncationRegistered(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(strings.Repeat("a", 100)))
	}))
	defer srv.Close()
	cfg := transport.DefaultConfig(1)
	cfg.MaxResponseBytes = 16
	out, err := doRequest(context.Background(), newClientCfg(t, srv.URL, cfg), "GET", "/x", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Truncated || !out.Evidence.Truncated {
		t.Fatal("el truncamiento debe quedar registrado en la evidencia (R2)")
	}
}

func TestEvidenceRedactionAndHash(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"password":123456,"secret":"topsecret"}`))
	}))
	defer srv.Close()
	out, err := doRequest(context.Background(), newClient(t, srv.URL), "GET", "/x", "tok", nil)
	if err != nil {
		t.Fatal(err)
	}
	raw := out.Evidence.ResponseRaw
	if strings.Contains(raw, "123456") || strings.Contains(raw, "topsecret") {
		t.Fatal("B-05: secretos numéricos/string no deben filtrarse a la evidencia")
	}
	if strings.Contains(out.Evidence.RequestRaw, "tok") {
		t.Fatal("Authorization debe ir redactado")
	}
	// R10: el hash debe recomputarse desde el cuerpo almacenado (tras "\n\n").
	idx := strings.Index(raw, "\n\n")
	if idx < 0 {
		t.Fatal("la evidencia debe separar cabeceras y cuerpo con línea en blanco")
	}
	body := raw[idx+2:]
	sum := sha256.Sum256([]byte(body))
	if hex.EncodeToString(sum[:]) != out.Evidence.BodyHash {
		t.Fatal("BodyHash debe ser verificable sobre los bytes almacenados")
	}
}
```

---

### `internal/checks/http.go`
*Language: `go` | Tokens: ~858 | Lines: 124*

```go
package checks

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/evidence"
)

type outcome struct {
	Status    int
	Header    http.Header
	Body      []byte // cuerpo ORIGINAL en memoria: solo para el oráculo, nunca se persiste
	Truncated bool
	Evidence  core.Evidence
}

func doRequest(ctx context.Context, api core.TargetClient, method, path, token string, red core.Redactor) (*outcome, error) {
	return doRequestJSON(ctx, api, method, path, token, nil, red)
}

func doRequestJSON(ctx context.Context, api core.TargetClient, method, path, token string, payload any, red core.Redactor) (*outcome, error) {
	if red == nil {
		red = evidence.DefaultRedactor()
	}
	u := strings.TrimSuffix(api.BaseURL(), "/") + path
	var pb []byte
	var rdr io.Reader
	if payload != nil {
		var err error
		pb, err = json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		rdr = bytes.NewReader(pb)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rdr)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if pb != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := api.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	limit := api.MaxBodyBytes() // R2: límite configurable, no hardcodeado
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	truncated := int64(len(body)) > limit
	if truncated {
		body = body[:limit]
	}

	redBody := red.RedactBody(body)
	if len(redBody) > 4096 {
		redBody = redBody[:4096]
		truncated = true
	}
	// R10: hash sobre los bytes EXACTOS almacenados (tras la línea en blanco).
	sum := sha256.Sum256(redBody)

	rawReq := fmt.Sprintf("%s %s\n", method, path)
	if token != "" {
		rawReq += "Authorization: Bearer [REDACTED]\n"
	}
	if pb != nil {
		rawReq += "Content-Type: application/json\n\n" + string(red.RedactBody(pb))
	}
	return &outcome{
		Status:    resp.StatusCode,
		Header:    resp.Header.Clone(),
		Body:      body,
		Truncated: truncated,
		Evidence: core.Evidence{
			RequestRaw:  rawReq,
			ResponseRaw: formatResponse(resp, redBody, red),
			StatusCode:  resp.StatusCode,
			BodyHash:    hex.EncodeToString(sum[:]),
			Truncated:   truncated,
		},
	}, nil
}

func formatResponse(resp *http.Response, redBody []byte, red core.Redactor) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "HTTP %d\n", resp.StatusCode)
	keys := make([]string, 0, len(resp.Header))
	for k := range resp.Header {
		keys = append(keys, k)
	}
	sort.Strings(keys) // orden determinista (reproducibilidad)
	for _, k := range keys {
		for _, v := range resp.Header[k] {
			fmt.Fprintf(&sb, "%s: %s\n", k, red.RedactHeader(k, v))
		}
	}
	sb.WriteByte('\n') // el cuerpo empieza aquí; BodyHash = sha256 de lo que sigue
	sb.Write(redBody)
	return sb.String()
}

func substitute(path, param, value string) string {
	return strings.ReplaceAll(path, "{"+param+"}", url.PathEscape(value))
}
```

---

### `internal/checks/misconfig.go`
*Language: `go` | Tokens: ~1,067 | Lines: 113*

```go
package checks

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/chamaleon/audit-tool/internal/core"
)

type MisconfigCheck struct{ Red core.Redactor }

func (MisconfigCheck) ID() string      { return "misconfig" }
func (MisconfigCheck) OWASP() string   { return "API8:2023" }
func (MisconfigCheck) Intrusive() bool { return false } // pasivo: GET anónimo

func (c MisconfigCheck) Run(ctx context.Context, api core.TargetClient, ep core.Endpoint, ids *core.IdentityStore) ([]core.Finding, error) {
	if ep.Method != http.MethodGet || len(ep.Params) > 0 {
		return nil, nil
	}
	out, err := doRequest(ctx, api, ep.Method, ep.Path, "", c.Red)
	if err != nil {
		return nil, err
	}
	if out.Status != http.StatusOK {
		return nil, nil
	}
	out.Evidence.Label, out.Evidence.Role = "attack", "anonymous"

	var fs []core.Finding
	lower := strings.ToLower(ep.Path)
	switch {
	case strings.Contains(lower, "debug"):
		if hasSensitive(out.Body) {
			sev := core.SeverityHigh
			if bytes.Contains(out.Body, []byte("password")) {
				sev = core.SeverityCritical
			}
			// OBS-2: secretos en JSON de depuración = recolección desde repositorio
			// expuesto (T1213) + descubrimiento activo (T1595.003). NO T1552.001.
			fs = append(fs, c.finding(ep, out, "debug-json",
				[]string{"CWE-489", "CWE-200"}, []string{"T1595.003", "T1213"},
				sev, core.ConfidenceHigh,
				fmt.Sprintf("Endpoint de depuración %s expone datos sensibles sin autenticación", ep.Path)))
		}
	case strings.HasSuffix(lower, ".env") || strings.Contains(lower, "config"):
		if looksLikeConfigFile(out.Body) {
			// OBS-2: archivo de configuración DESCARGABLE sí es T1552.001.
			fs = append(fs, c.finding(ep, out, "env-file",
				[]string{"CWE-538", "CWE-200"}, []string{"T1595.003", "T1552.001"},
				core.SeverityCritical, core.ConfidenceHigh,
				fmt.Sprintf("Archivo de configuración descargable %s expuesto (credenciales en archivo)", ep.Path)))
		}
	case strings.Contains(lower, "swagger") || strings.Contains(lower, "openapi"):
		if bytes.Contains(out.Body, []byte("paths")) || bytes.Contains(out.Body, []byte("swagger")) {
			fs = append(fs, c.finding(ep, out, "swagger",
				[]string{"CWE-200"}, []string{"T1595.003"},
				core.SeverityLow, core.ConfidenceMedium,
				fmt.Sprintf("Especificación Swagger/OpenAPI expuesta públicamente en %s", ep.Path)))
		}
	}

	// Cabeceras y CORS: hallazgos scan-wide; el engine los deduplica por clave estable.
	if out.Header.Get("X-Content-Type-Options") == "" {
		fs = append(fs, c.finding(ep, out, "headers",
			[]string{"CWE-693"}, []string{"T1595.002"},
			core.SeverityLow, core.ConfidenceHigh,
			"Falta cabecera de seguridad X-Content-Type-Options"))
	}
	if out.Header.Get("Access-Control-Allow-Origin") == "*" {
		fs = append(fs, c.finding(ep, out, "cors",
			[]string{"CWE-942"}, []string{"T1595.002"},
			core.SeverityMedium, core.ConfidenceHigh,
			"CORS permisivo (Access-Control-Allow-Origin: *)"))
	}
	return fs, nil
}

func (MisconfigCheck) finding(ep core.Endpoint, out *outcome, variant string, cwe, mitre []string, sev core.Severity, conf core.Confidence, summary string) core.Finding {
	return core.Finding{
		CheckID: "misconfig", Variant: variant, OWASP: "API8:2023",
		CWE: cwe, MITRE: mitre, Severity: sev, Confidence: conf,
		Summary: summary, Endpoint: ep,
		Evidence:   []core.Evidence{out.Evidence},
		References: []string{"https://owasp.org/API-Security/editions/2023/en/0xa8-security-misconfiguration/"},
		Timestamp:  time.Now(),
	}
}

func hasSensitive(body []byte) bool {
	for _, k := range []string{"password", "secret", "token", "api_key"} {
		if bytes.Contains(body, []byte(k)) {
			return true
		}
	}
	return false
}

func looksLikeConfigFile(body []byte) bool {
	if !bytes.Contains(body, []byte("=")) {
		return false
	}
	for _, k := range []string{"PASSWORD", "SECRET", "KEY", "TOKEN"} {
		if bytes.Contains(body, []byte(k)) {
			return true
		}
	}
	return false
}
```

---

### `internal/checks/suite.go`
*Language: `go` | Tokens: ~183 | Lines: 30*

```go
package checks

import "github.com/chamaleon/audit-tool/internal/core"

type suite struct{ checks []core.Check }

func (s suite) Checks() []core.Check { return s.checks }

func NewSuite(module string) core.Suite {
	all := []core.Check{BolaCheck{}, AuthCheck{}, MisconfigCheck{}}
	if module == "" || module == "all" {
		return suite{checks: all}
	}
	var selected []core.Check
	for _, c := range all {
		if c.ID() == module {
			selected = append(selected, c)
		}
	}
	return suite{checks: selected}
}

// R7: contratos verificados en compilación.
var (
	_ core.Check = BolaCheck{}
	_ core.Check = AuthCheck{}
	_ core.Check = MisconfigCheck{}
	_ core.Suite = suite{}
)
```

---

### `internal/checks/vampi_test.go`
*Language: `go` | Tokens: ~488 | Lines: 61*

```go
package checks

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chamaleon/audit-tool/internal/core"
)

func TestAuthWeakSecretPositive(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if tok == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if tok == "tokenA" {
			w.Write([]byte(`{"username":"userA"}`))
			return
		}
		parts := strings.Split(tok, ".")
		if len(parts) != 3 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		hb, err := base64.RawURLEncoding.DecodeString(parts[0])
		if err != nil || !strings.Contains(string(hb), "HS256") {
			w.WriteHeader(http.StatusUnauthorized) // rechaza alg:none
			return
		}
		w.Write([]byte(`{"username":"userA"}`)) // acepta HS256 (clave débil)
	}))
	defer srv.Close()
	ep := core.Endpoint{Method: "GET", Path: "/me"}
	fs, err := AuthCheck{}.Run(context.Background(), newClient(t, srv.URL), ep, testIDs(""))
	if err != nil || len(fs) != 1 || fs[0].Variant != "weak-secret" {
		t.Fatalf("esperado weak-secret, got %d (err=%v)", len(fs), err)
	}
}

func TestAuthWeakSecretNegative(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if tok == "tokenA" {
			w.Write([]byte(`{"username":"userA"}`))
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()
	ep := core.Endpoint{Method: "GET", Path: "/me"}
	fs, _ := AuthCheck{}.Run(context.Background(), newClient(t, srv.URL), ep, testIDs(""))
	if len(fs) != 0 {
		t.Fatal("no debe marcar si rechaza alg:none y todas las re-firmas")
	}
}
```

---

### `docs/_anteproyecto_raw.txt`
*Language: `text` | Tokens: ~8,418 | Lines: 1,026*

```text
===== PAGE 1 =====


 
Caracas, 1 de noviembre de 2026
 
Grupo 3 – Simón Manjoud - C.I. 31.046.049, Ángel Godón - C.I. 32.400.110, Axander Chavarri 
- C.I. 31.561.822, Gerhard Castro - C.I. 30.313.726
 
Ciberseguridad Ofensiva (Teoría) – NRC: 17139
 
 
 
 
 
 
 
 
 
 
 
 
Control de versiones
 
Versión
 
Fecha
 
Cambios
 
Autor(es)
 
1.0.0
 
26/10/2026
 
Redacción inicial del 
anteproyecto
 
Simón Manjoud
 
1.0.1
 
27/10/2026
 
Especificación de 
alcance y 
limitaciones
 
Simón Manjoud,
 
Gerhard Castro
 
1.0.2
 
28/10/2026
 
Profundizar la 
descripción del 
problema y 
justificación
 
Gerhard Castro, 
Axander Chavarri,
 
Ángel Godón
 
1.0.3
 
31/10/2026
 
Redacción final
 
Simón Manjoud,
 
Gerhard Castro, 
Axander Chavarri,
 
Ángel Godón
 
OWASP API
 
SECURITY
 

===== PAGE 2 =====


Tabla de Contenidos 
 
3.2. Descripción del problema ........................................................................................................ 1 
3.3. Objetivos y Alcance ................................................................................................................. 4 
3.3.1. Objetivo General ............................................................................................................... 4 
3.3.2. Objetivos específicos ........................................................................................................ 4 
3.3.3. Alcance .............................................................................................................................. 5 
3.3.4. Limitaciones ...................................................................................................................... 6 
3.4. Selección y especificación de vulnerabilidades ....................................................................... 7 
3.5. Mapeo metodológico: Mitre Att&ck ........................................................................................ 8 
3.6. Arquitectura de la herramienta ................................................................................................. 9 
3.7. Entorno de pruebas ................................................................................................................ 10 
3.8. Componente ético y legal ....................................................................................................... 10 
3.9. Organización del equipo de trabajo ........................................................................................11 
3.10. Referencias bibliográficas .................................................................................................... 12 
3.11. Anexos .................................................................................................................................. 14 
 

===== PAGE 3 =====


pág. 1 
 
3.2. Descripción del problema 
Hoy en día, buena parte del software no funciona de forma aislada, sino que se comunica con 
otros sistemas a través de APIs (interfaces de programación de aplicaciones). Una aplicación móvil 
que consulta el saldo de una cuenta, una página web que muestra el historial de pedidos o un 
servicio que valida un pago lo hacen, por detrás, pidiéndole datos a una API. Esto convierte a las 
APIs en una pieza central de las aplicaciones modernas y, al mismo tiempo, en uno de los objetivos 
más atractivos para los atacantes: si una API no controla bien quién accede a qué información, un 
atacante puede llegar directamente a los datos sin necesidad de vulnerar la interfaz visible del 
sistema. La propia OWASP señala que, desde la primera edición de su lista en 2019, la seguridad 
de APIs se ha consolidado como una referencia para la industria debido al papel central que estas 
interfaces cumplen en la arquitectura de las aplicaciones actuales (OWASP Foundation, 2023). 
 
El problema que aborda este proyecto es que muchas APIs presentan fallos de seguridad que 
no siempre son evidentes y que se repiten de un sistema a otro. Tres de los más frecuentes y de 
mayor impacto son la autorización rota a nivel de objeto (
API1:2023
), que permite que un usuario 
acceda a datos que pertenecen a otro; la autenticación rota (
API2:2023
), que ocurre cuando el 
mecanismo que verifica la identidad del usuario es débil o se puede engañar; y la configuración de 
seguridad incorrecta (
API8:2023
), que deja expuestos ajustes inseguros como endpoints de 
depuración accesibles o mensajes de error que revelan información interna (OWASP Foundation, 
2023). Estos tres fallos están relacionados entre sí, ya que una mala configuración puede facilitar 
un fallo de autenticación, y un fallo de autenticación puede abrir la puerta a un fallo de 
autorización, lo que los hace especialmente interesantes para estudiarlos en conjunto (Akamai 
Technologies, s.f.). 
 
Lejos de ser un problema teórico, estas debilidades han estado detrás de algunas de las 
mayores filtraciones de datos de los últimos años, y llamativamente en empresas grandes y con 
recursos. En septiembre de 2022, la empresa de telecomunicaciones australiana Optus sufrió una 
de las mayores brechas de datos de la historia del país, exponiendo la información personal de 
cerca de 10 millones de clientes. La causa no fue un ataque sofisticado, sino una API accesible 
públicamente que no exigía autenticación y que, además, usaba identificadores de cliente 

===== PAGE 4 =====


pág. 2 
 
consecutivos, lo que permitía al atacante recorrerlos uno por uno para extraer registros ajenos 
(Toulas, 2023; apisecurity.io, 2022). Este caso combina directamente dos de las vulnerabilidades 
elegidas: la autenticación rota (API2) por el endpoint sin protección, y la autorización rota a nivel 
de objeto (API1) por la posibilidad de enumerar identificadores para acceder a datos de otros 
usuarios. 
 
Un patrón muy similar se repitió pocos meses después. En enero de 2023, T-Mobile reveló (en 
un documento presentado ante la Comisión de Bolsa y Valores de Estados Unidos (SEC)) que un 
atacante había abusado de una sola de sus APIs para robar datos de aproximadamente 37 millones 
de cuentas de clientes, y que la actividad maliciosa había pasado desapercibida durante más de un 
mes antes de ser detectada (Krebs, 2023). El hecho de que dos compañías de gran tamaño fueran 
afectadas por fallos de seguridad en sus APIs, con un mismo tipo de causa de fondo, muestra que 
no se trata de incidentes aislados, sino de una debilidad estructural y recurrente en la forma en que 
se construyen y configuran las APIs. 
 
La motivación para elegir la superficie de APIs (OWASP API Security Top 10, 2023) y no otra 
de las opciones disponibles responde precisamente a esta relevancia práctica. Es una superficie 
acotada, muy presente en el software actual y que permite demostrar de forma clara y 
automatizable el comportamiento de un atacante: a diferencia de una aplicación web completa, una 
API expone un conjunto de puntos de acceso bien definidos, lo que facilita construir una 
herramienta que los recorra, los pruebe y evidencie los fallos de manera ordenada. Para asegurar 
que el análisis sea riguroso y verificable, el proyecto se apoya en dos referencias de uso estándar 
en la industria: el OWASP API Security Top 10, que describe y clasifica los riesgos de seguridad 
propios de las APIs (OWASP Foundation, 2023), y la matriz Enterprise de MITRE ATT&CK, que 
cataloga las tácticas y técnicas reales que utilizan los atacantes y que servirá para mapear el 
funcionamiento de la herramienta (MITRE, s.f.). 
 
Finalmente, la relevancia del proyecto está en que la herramienta no se queda en señalar los 
fallos, sino que también busca apoyar su corrección y detección, cerrando el ciclo entre el ataque 
y la defensa. Como se observó en los casos de Optus y T-Mobile, la ausencia de monitoreo 
adecuado permitió que los accesos indebidos pasaran inadvertidos durante semanas o meses; por 

===== PAGE 5 =====


pág. 3 
 
eso, una herramienta que además de evidenciar el fallo sugiera cómo detectarlo aporta un valor 
educativo y práctico real. De esta manera, el trabajo le permite al equipo aprender cómo se piensan 
y se construyen las herramientas de seguridad ofensiva, y demostrar sobre un entorno controlado 
por qué estos tres fallos son peligrosos y cómo se pueden evidenciar de forma automatizada y 
responsable. 
 
 

===== PAGE 6 =====


pág. 4 
 
3.3. Objetivos y Alcance 
3.3.1. Objetivo General 
Desarrollar una herramienta de auditoría de seguridad capaz de identificar, comprobar y 
evidenciar de forma automatizada tres vulnerabilidades del OWASP API Security Top 10, Broken 
Object Level Authorization (API1:2023), Broken Authentication (API2:2023) y Security 
Misconfiguration (API8:2023), sobre una API desplegada en un entorno de laboratorio controlado, 
generando además las recomendaciones de defensa y detección para cada hallazgo. 
 
3.3.2. Objetivos específicos 

 
Implementar un módulo de descubrimiento que identifique los endpoints de la API 
objetivo, aprovechando su especificación OpenAPI/Swagger cuando esté disponible, 
y que recopile los identificadores de objeto necesarios para las pruebas. 

 
Construir un motor de comparación por identidades que ejecute las mismas peticiones 
como distintos usuarios (legítimo, un segundo usuario, anónimo y un token falsificado) 
y registre las diferencias entre sus respuestas. 

 
Detectar las tres vulnerabilidades seleccionadas a partir del análisis de esas diferencias, 
asignando a cada hallazgo un nivel de severidad y de confianza. 

 
Generar automáticamente, por cada vulnerabilidad confirmada, una propuesta de 
mitigación y una regla de detección que sirva de apoyo a la defensa. 

 
Producir un reporte de resultados en los formatos JSON y HTML que incluya la 
evidencia (petición y respuesta) de cada fallo encontrado. 

 
Incorporar las salvaguardas éticas exigidas: restringir la ejecución únicamente a 
objetivos autorizados del laboratorio y mostrar un banner de advertencia que el usuario 
deba aceptar antes de iniciar las pruebas. 

 
Verificar el correcto funcionamiento de la herramienta ejecutándola contra el entorno 
vulnerable de pruebas y comprobando que las tres vulnerabilidades son detectadas y 
evidenciadas. 

===== PAGE 7 =====


pág. 5 
 
3.3.3. Alcance 
La herramienta funcionará como una aplicación de consola que recibe como entrada la 
dirección de una API alojada en el entorno de laboratorio y, tras la aceptación del banner ético, 
ejecuta sobre ella las pruebas de las tres vulnerabilidades mencionadas. Analizará las respuestas 
de la API comparando el comportamiento ante distintas identidades de usuario, confirmará los 
fallos encontrados con su respectiva evidencia y entregará un reporte final con los hallazgos, su 
nivel de riesgo y las recomendaciones de corrección y detección correspondientes. Todas las 
pruebas que realiza son de solo lectura, es decir, están pensadas para evidenciar el fallo sin alterar 
ni dañar la información del sistema objetivo. 
 
La herramienta no está diseñada para atacar sistemas reales ni objetivos fuera del laboratorio: 
su ejecución queda limitada por código a direcciones autorizadas (como 127.0.0.1, la subred del 
laboratorio o un dominio de prueba declarado), y rechazará cualquier otro destino. No realiza 
escaneo de puertos ni reconocimiento de red fuera del entorno montado para la demostración. No 
cubre las diez categorías del OWASP API Top 10, sino únicamente las tres seleccionadas. No 
incluye acciones destructivas como borrar, modificar o exfiltrar datos, ni técnicas de denegación 
de servicio o de fuerza bruta agresiva que puedan afectar la disponibilidad del objetivo. Tampoco 
busca vulnerabilidades en otras superficies (aplicaciones web tradicionales, modelos de IA, 
infraestructura), ya que el proyecto se enfoca exclusivamente en la seguridad de APIs. Finalmente, 
no pretende reemplazar a una auditoría profesional completa ni a herramientas comerciales del 
mercado, sino servir como un proyecto académico que demuestra, de forma controlada, la 
mentalidad y el funcionamiento de una herramienta de seguridad ofensiva. 
  

===== PAGE 8 =====


pág. 6 
 
3.3.4. Limitaciones 

 
Se enfoca exclusivamente en la superficie de 
APIs
; no evalúa aplicaciones web 
tradicionales, modelos de inteligencia artificial, ni infraestructura de red o sistemas 
operativos. 

 
En el módulo de autenticación (API2), el análisis se centra en tokens de tipo 
JWT
, 
por ser el mecanismo más extendido y el que usa el entorno de pruebas. No cubre otros 
esquemas como OAuth completo, API keys o cookies de sesión tradicionales. 

 
Solo prueba APIs que se comuniquen por 
HTTP/HTTPS
 siguiendo un estilo 
REST; no soporta otros formatos como SOAP, GraphQL o gRPC.
 

 
El funcionamiento se demuestra sobre un 
entorno vulnerable desplegado 
localmente
 
y preparado por el equipo; los resultados son válidos dentro de ese laboratorio 
y no representan la seguridad de ningún sistema real. 
 
 

===== PAGE 9 =====


pág. 7 
 
3.4. Selección y especificación de vulnerabilidades 
 
Campo 
API1:2023 — BOLA 
API2:2023 — Broken 
Authentication
 
API8:2023 — Security 
Misconfiguration
 
Vector de ataque
 La API autentica al usuario, pero no 
verifica que sea el dueño del objeto 
solicitado. Cambiando el 
identificador del recurso, un 
usuario legítimo accede a datos de 
otro. 
El mecanismo de identidad 
es débil: la API acepta un 
JWT sin firma (alg:none) o 
firmado con clave 
adivinable, o no limita los 
intentos de inicio de sesión 
(fuerza bruta).
 
Ajustes inseguros: endpoints de 
depuración accesibles, errores que 
filtran información interna, 
cabeceras de seguridad ausentes o 
CORS permisivo (Access-
Control-Allow-Origin: *). 
Escenario 
mínimo de 
prueba
 
GET /books/v1/{book_title} 
(VAmPI). Parámetro: book_title. El 
Usuario A, con su propio token, 
pide un libro del Usuario B y 
obtiene su campo "secret". 
GET /users/v1/me con 
Authorization: Bearer 
<token>. La herramienta 
falsifica el token (alg:none o 
re-firma con diccionario) y 
prueba si lo acepta; repite 
POST /users/v1/login para 
medir bloqueo.
 
GET /users/v1/_debug (VAmPI) 
devuelve todos los usuarios con 
sus contraseñas. Además, se 
revisan las cabeceras (falta de X-
Content-Type-Options / CSP) y la 
política de CORS. 
Vulnerabilidades 
registradas
 
CWE-639 
(Authorization Bypass 
Through User-
Controlled Key); 
CWE-285. 
CVE-2026-11369 
(IDOR en API 
de comentarios; NVD).
 
CWE-347 
(Improper 
Verification of 
Cryptographic Signature); 
CWE-287 / CWE-307. 
CVE-2022-23540 
(bypass 
de firma JWT en 
jsonwebtoken; NVD).
 
CWE-16 
(Configuration); CWE
-
942 (Permissive Cross-domain 
Policy); CWE
-209. 
CVE-2022-26969 
(CORS 
permisivo por defecto en 
Directus; NVD).
 
Evidencia que 
produce la 
herramienta
 
Petición/respuesta con token de A y 
200 OK sobre recurso de B, 
comparada con la del dueño 
legítimo y la del anónimo (401). 
Registra ID probado, código de 
estado y hash del cuerpo. 
Token original vs. token 
manipulado y la respuesta: 
un 200 OK con el token 
falso en un endpoint 
protegido prueba que no se 
verifica la firma. Pares 
petición/respuesta con hash.
 
Respuesta del endpoint de 
depuración con datos sensibles 
y/o lista de cabeceras faltantes o 
mal configuradas. Registra 
endpoint, código de estado y 
fragmento de la respuesta. 
 
 
 

===== PAGE 10 =====


pág. 8 
 
3.5. Mapeo metodológico: Mitre Att&ck 
Fase de la 
herramienta
 
Táctica 
ATT&CK
 
Técnica (ID)
 
Justificación
 
Descubrimiento — 
mapeo de endpoints
 
Reconnaissance 
(TA0043) 
T1595.003:
 Active Scanning: 
Wordlist Scanning 
Enumera rutas de la API con diccionario cuando no 
hay especificación. 
Descubrimiento — 
fingerprinting
 
Reconnaissance 
(TA0043) 
T1595.002:
 Active Scanning: 
Vulnerability Scanning 
Sondea cabeceras y configuración para detectar 
debilidades. 
Descubrimiento — 
cosecha de 
identificadores
 
Reconnaissance 
(TA0043) 
T1589:
 Gather Victim Identity 
Information 
Recopila usuarios e IDs de objeto que alimentan las 
pruebas. 
Acceso a la API 
objetivo
 
Initial Access 
(TA0001) 
T1190:
 Exploit Public-Facing 
Application 
La API expuesta es el punto de entrada que se 
audita. 
BOLA — 
enumeración de 
objetos (API1)
 
Discovery 
(TA0007) 
T1087:
 Account Discovery Recorre identificadores de objeto/usuario para 
hallar recursos ajenos. 
BOLA — acceso 
cruzado (API1)
 
Collection 
(TA0009) 
T1213: 
Data from Information 
Repositories 
Obtiene datos de otros usuarios por autorización 
rota. 
Broken Auth — 
fuerza bruta (API2)
 
Credential 
Access 
(TA0006) 
T1110:
 Brute Force Prueba credenciales y mide la ausencia de bloqueo 
en el login. 
Broken Auth — 
falsificar JWT 
(API2)
 
Credential 
Access 
(TA0006) 
T1606:
 Forge Web Credentials 
(técnica padre). 
Forja o altera el token de sesión (JWT). Se usa la 
técnica padre porque las subtécnicas de T1606 
(.001 Web Cookies y .002 SAML Tokens) no 
describen un bearer token JWT; el padre encaja sin 
forzar la analogía. 
Broken Auth — usar 
token válido/ajeno 
(API2)
 
Defense Evasion 
(TA0005) 
T1078:
 Valid Accounts Emplea un token aceptado como si fuera un usuario 
legítimo. 
Misconfig — 
rutas/archivos 
expuestos (API8)
 
Discovery 
(TA0007) 
T1083:
 File and Directory Discovery 
Detecta endpoints de debug, swagger o .env 
accesibles. 
Misconfig — 
cuentas por defecto 
(API8)
 
Initial Access 
(TA0001) 
T1078.001:
 Valid Accounts: Default 
Accounts 
Prueba credenciales por defecto que no fueron 
cambiadas. 
Misconfig — 
secretos filtrados 
(API8)
 
Credential 
Access 
(TA0006) 
T1552.001:
 Unsecured Credentials: 
Credentials In Files 
Localiza secretos expuestos en respuestas o 
configuración. 

===== PAGE 11 =====


pág. 9 
 
3.6. Arquitectura de la herramienta 
En relación al diagrama, la herramienta se organiza en módulos desacoplados que se 
comunican mediante estructuras de datos definidas. El diagrama representa su flujo de extremo a 
extremo: desde la entrada por línea de comandos, el Núcleo (core) carga la configuración y aplica 
las salvaguardas; una decisión verifica que el objetivo esté en la lista blanca y, de no estarlo, aborta 
la ejecución. Luego el Descubrimiento (recon) identifica los endpoints y cosecha los 
identificadores de objeto. El Motor diferencial, alimentado por el Almacén de identidades (usuario 
legítimo, segundo usuario, anónimo y token falsificado), ejecuta la matriz de endpoint x identidad. 
Sobre ella actúan las 3 vulnerabilidades escogidas. Cada hallazgo pasa al Generador de 
contramedidas (mitigación y regla de detección). 
 
Para el desarrollo de la herramienta, se utilizará el lenguaje de programación 
Go
, usando solo 
su biblioteca estándar, porque esta cubre de forma nativa las necesidades del proyecto y permite 
cumplir la prohibición de librerías externas construyendo cada componente: el cliente HTTP con 
net/http; los tokens JWT con encoding/base64, cryp
to/hmac y crypto/sha256 (implementarlos a 
mano evidencia comprensión del fallo de autenticación); la concurrencia con goroutines, sync y 
context; la consola con flag; y los re
portes con encoding/json y html/template. El resultado es un 
único binario estático, portable y reproducible. 
 
En la herramienta, se invoca desde la consola con el objetivo autorizado y las opciones --
target, --spec (OpenAPI, opcional), --userA/--userB, --module (bola, auth, misconfig o todos), --
output y --format (json, html o ambos). La salida es un reporte JSON y/o HTML que, por cada 
hallazgo, incluye el identificador OWASP/CWE, su severidad y confianza, el par 
petición/respuesta que lo evidencia, su hash de integridad y la contramedida sugerida. 
 
Se eligió un motor diferencial en lugar de módulos sueltos, porque los fallos de autorización 
y autenticación solo se observan comparando lo que un usuario puede hacer frente a otro, lo que 
reduce los falsos positivos. La criptografía del JWT se implementa a mano para comprender el 
fallo en vez de delegarlo. Los módulos desacoplados se prueban por separado y reparten el trabajo, 
y las salvaguardas viven en el núcleo, de modo que ningún módulo de ataque se ejecuta sin pasar 
antes por ellas. 

===== PAGE 12 =====


pág. 10 
 
3.7. Entorno de pruebas 
Tipo de entorno:
 contenedor Docker (v.
 
29.9.1) desplegado en la máquina local del equipo. 
Aplicación vulnerable base:
 VAmPI (
The Vulnerable API
, basada en Flask; autor erev0s), una 
API REST con vulnerabilidades del OWASP API Security Top 10 que incluye un interruptor 
vulnerable/seguro (variable de entorno vulnerable) para contrastar resultados y reducir falsos 
positivos/negativos. Repositorio oficial: https://github.com/erev0s/VAmPI (rama master). 
Imagen oficial de Docker Hub: erev0s/vampi:latest, fijada por digest 
sha256
. 
Lenguaje de la herramienta:
 Go 
1.27
. 
Endpoints relevantes:
 BOLA: GET /books/v1/{book}
; Broken Authentication (JWT)
: GET 
/users/v1/me, POST /users/v1/login
; Security Misconfiguration
: GET /users/v1/_debug. 
Recursos requeridos:
 Docker Engine, aprox. 1 vCPU, 512 MB–1 GB de RAM y el puerto 
5000
 
libre. 
Datos de prueba:
 dos usuarios legítimos (A y B), cada uno con su token y un libro propio 
con su campo secret, para evidenciar el acceso cruzado del caso BOLA. 
Repositorio del proyecto:
 repositorio Git privado del equipo (GitHub/GitLab), con acceso 
restringido a los integrantes y al docente. 
 
3.8. Componente ético y legal 
Hardcoding de objetivos: 
función de validación (lista blanca) que solo permite 
127.0.0.1, ::1, la subred del laboratorio o los dominios de prueba declarados; resuelve el 
host y comprueba que la IP resultante pertenezca a la lista (evitando el bypass por DNS 
rebinding) y aborta cualquier otro destino antes de cargar los módulos de ataque. 
Banner 
de advertencia ética: 
al ejecutarse, la herramienta muestra un descargo de 
responsabilidad que el usuario debe aceptar de forma explícita antes de lanzar los módulos; 
la aceptación se registra con marca de tiempo en el log de evidencia. 
Marco legal: 
se 
referencia la Ley Especial contra los Delitos Informáticos de Venezuela, que tipiﬁca el 
acceso no autorizado a sistemas. 
Compromiso: 
se ﬁrma el documento de código de ética 
y conducta profesional, bajo la ﬁlosofía del hacking ético (White Hat). 
 

===== PAGE 13 =====


pág. 11 
 
3.9. Organización del equipo de trabajo
 
Roles por integrante: Simón Manjoud (líder técnico): coordina el proyecto y desarrolla el 
motor diferencial y los oráculos de API1, API2 y API8. Ángel Godón (responsable de 
reconocimiento e identidades): módulo de descubrimiento (endpoints e ingesta OpenAPI) y 
almacén de identidades. Axander Chavarri (responsable de contramedidas y reporte): 
generador de mitigaciones y reglas de detección, y módulo de reporte en JSON/HTML. 
Gerhard Castro (responsable del entorno de pruebas y aseguramiento de calidad (QA)): 
despliegue de VAmPI, datos de prueba y validación de los resultados. 
 
Metodología y coordinación: el trabajo se gestiona en un repositorio Git privado con una 
rama por módulo; cada cambio se integra mediante pull request que requiere la aprobación 
de al menos dos integrantes antes de fusionarse a la rama principal. La coordinación se 
realiza en una reunión semanal de sincronización y las tareas se registran como issues del 
repositorio, de modo que la distribución sea equilibrada y veriﬁcable a través de los 
commits. 
 
Resolución de conﬂictos: ante un desacuerdo técnico que no se resuelva en la revisión 
del pull request, decide el líder técnico (Simón Manjoud); si el desacuerdo es de alcance o 
planiﬁcación, se resuelve por mayoría simple del equipo. El repositorio es privado, con 
acceso restringido únicamente a los integrantes y al docente de la materia. 
 
 

===== PAGE 14 =====


pág. 12 
 
3.10. Referencias bibliográficas 
Akamai Technologies. (s.f.). 
Las 10 principales vulnerabilidades de seguridad de las API según 
OWASP
 [Lista de comprobación]. Recuperado el 27 de octubre de 2026, de 
https://www.akamai.com/content/dam/site/es/documents/brochure/owasp-api-top-10.pdf
 
apisecurity.io. (2022). 
Issue 203: Optus data breach, API security guide, AuthN/AuthZ 
vulnerabilities
. Recuperado el 27 de octubre de 2026, de 
https://apisecurity.io/issue-203-optus-
data-breach-api-security-guide-authn-authz-vulnerabilities/
 
Krebs, B. (2023, 19 de enero). 
New T-Mobile breach affects 37 million accounts
. 
KrebsOnSecurity. Recuperado el 27 de octubre de 2026, de 
https://krebsonsecurity.com/2023/01/new-t-mobile-breach-affects-37-million-accounts/
 
MITRE. (s.f.). 
ATT&CK Matrix for Enterprise
. Recuperado el 27 de octubre de 2026, de 
https://attack.mitre.org/matrices/enterprise/
 
OWASP Foundation. (2023). 
OWASP API Security Top 10 2023
. Recuperado el 27 de octubre 
de 2026, de 
https://owasp.org/API-Security/editions/2023/en/0x00-toc/
 
OWASP Foundation. (2023). 
API1:2023 Broken Object Level Authorization
. OWASP API 
Security Top 10 2023. Recuperado el 29 de octubre de 2026, de 
https://owasp.org/API-
Security/editions/2023/en/0xa1-broken-object-level-authorization/
 
OWASP Foundation. (2023). 
API2:2023 Broken Authentication
. OWASP API Security Top 10 
2023. Recuperado el 29 de octubre de 2026, de 
https://owasp.org/API-
Security/editions/2023/en/0xa2-broken-authentication/
 
OWASP Foundation. (2023). 
API8:2023 Security Misconfiguration
. OWASP API Security Top 
10 2023. Recuperado el 29 de octubre de 2026, de
 https://owasp.org/API-
Security/editions/2023/en/0xa8-security-misconfiguration/
 
Toulas, B. (2023). 
T-Mobile says hackers stole data on 37 million customers
. 
BleepingComputer. Recuperado el 27 de octubre de 2026, de 
https://www.bleepingcomputer.com/news/security/t-mobile-says-hackers-stole-data-on-37-
million-customers/
 
NIST. (2022). CVE-2022-23540 detail. National Vulnerability Database. Recuperado el 28 de 
octubre de 2026, de 
https://nvd.nist.gov/vuln/detail/CVE-2022-23540 
NIST. (2022). CVE-2022-26969 detail. National Vulnerability Database. Recuperado el 28 de 
octubre de 2026, de 
https://nvd.nist.gov/vuln/detail/CVE-2022-26969
 
NIST. (2026). CVE-2026-11369 detail. National Vulnerability Database. Recuperado el 28 de 
octubre de 2026, de 
https://nvd.nist.gov/vuln/detail/CVE-2026-11369
 

===== PAGE 15 =====


pág. 13 
 
MITRE. (s.f.). CWE-16: Configuration. Common Weakness Enumeration. Recuperado el 28 de 
octubre de 2026, de 
https://cwe.mitre.org/data/definitions/16.html
 
MITRE. (s.f.). CWE-209: Generation of Error Message Containing Sensitive Information. 
Recuperado el 28 de octubre de 2026, de 
https://cwe.mitre.org/data/definitions/209.html
 
MITRE. (s.f.). CWE-285: Improper Authorization. Recuperado el 28 de octubre de 2026, de 
https://cwe.mitre.org/data/definitions/285.html
 
MITRE. (s.f.). CWE-287: Improper Authentication. Recuperado el 28 de octubre de 2026, de 
https://cwe.mitre.org/data/definitions/287.html
 
MITRE. (s.f.). CWE-307: Improper Restriction of Excessive Authentication Attempts. 
Recuperado el 28 de octubre de 2026, de 
https://cwe.mitre.org/data/definitions/307.html
 
MITRE. (s.f.). CWE-347: Improper Verification of Cryptographic Signature. Recuperado el 28 
de octubre de 2026, de 
https://cwe.mitre.org/data/definitions/347.html
 
MITRE. (s.f.). CWE-639: Authorization Bypass Through User-Controlled Key. Recuperado el 
28 de octubre de 2026, de 
https://cwe.mitre.org/data/definitions/639.html
 
MITRE. (s.f.). CWE-942: Permissive Cross-domain Policy with Untrusted Domains. Recuperado 
el 28 de octubre de 2026, de 
https://cwe.mitre.org/data/definitions/942.html
 
GitHub. (2022). jsonwebtoken vulnerable to signature validation bypass due to insecure default 
algorithm in jwt.verify() (GHSA-qwph-4952-7xr6). GitHub Advisory Database. Recuperado el 
28 de octubre de 2026, de 
https://github.com/advisories/GHSA-qwph-4952-7xr6
 
GitHub. (2022). Directus — insecure default value for CORS configuration (GHSA-g27j-74fp-
xfpr). GitHub Advisory Database. Recuperado el 28 de octubre de 2026, de 
https://github.com/advisories/GHSA-g27j-74fp-xfpr
 
 
 
 
 
 

===== PAGE 16 =====


pág. 14
 
 
3.11. Anexos
 
Nota:
 los diagramas se pueden ver en el siguiente link
 
https://lucid.app/lucidchart/a1362bea-e462-4d17-
b6e6-65910864d4d1/edit?viewport_loc=-374%2C-
236%2C1813%2C995%2CuntHIhlledMJ&invitationId=inv_9ba5ca8c-5696-4e68-a11f-0a309cad9a48
 
 
Anexo 1. Diagrama de arquitectura de la herramienta
 

===== PAGE 17 =====


pág. 15
 
 
 
Anexo 2. Flujo de datos de la herramienta.
 
 
============================================================
 
  Chamaleon — Auditor de Seguridad de APIs (OWASP API Top 10)
 
============================================================
 
                 ADVERTENCIA LEGAL Y ETICA
 
 
 
 Esta herramienta realiza pruebas de seguridad ofensiva
 
 (identificacion y evidencia de vulnerabilidades) UNICAMENTE
 
 sobre objetivos para los que usted posee autorizacion
 
 explicita. Las pruebas son de solo lectura (no destructivas).
 
 
 
 El uso contra sistemas de terceros SIN autorizacion puede
 
 constituir delito conforme a la Ley Especial contra los
 
 Delitos Informaticos de la Republica Bolivariana de
 
 Venezuela (Gaceta Oficial N.o 37.313 del 30/10/2001), que
 
 tipifica, entre otros, el Acceso indebido (Art. 6) y el
 
 Sabotaje o dano a sistemas (Art. 7).
 
 
 
 Objetivo autorizado de esta ejecucion : 127.0.0.1 (laboratorio)
 
 Modo de operacion                     : solo lectura / PoC
 
 
 
 Al continuar, usted declara que:
 
   (1) cuenta con autorizacion para auditar el objetivo;
 
   (2) asume la responsabilidad legal del uso de la herramienta;
 
   (3) usara los resultados con fines de defensa y mejora.
 
 
 
 Esta aceptacion quedara registrada con fecha y hora.
 
------------------------------------------------------------
 
 Acepta estas condiciones y confirma su autorizacion? [s/N]:
 
============================================================
 
Anexo 3. Banner de advertencia ética (borrador).
 
  

===== PAGE 18 =====


pág. 16
 
 
Petición de prueba
 
anónimo
 
Usuario 
A
 
Usuario 
B
 
Token 
forjado
 
Veredicto
 
GET /books/v1/{recurso de 
A}
 
401
 
200
 
200
 
—
 
Correcto
 
GET /books/v1/{recurso de 
B}  (token de A)
 
401
 
200
 
200 
(dueño)
 
—
 
BOLA — API1
 
GET /users/v1/me  
(protegido)
 
401
 
200
 
200
 
200
 
Broken Auth — 
API2
 
GET /users/v1/_debug
 
200
 
200
 
200
 
—
 
Misconfig — API8
 
Anexo 4. Ejemplo de la matriz de autorización (endpoint x identidad). 
Lectura: en la fila 2, el 
Usuario A obtiene 200 sobre un recurso del Usuario B (debería ser 403); en la fila 3, el token 
forjado con alg:none es aceptado (200) en un endpoint protegido; en la fila 4, un recurso de 
depuración responde 200 a cualquiera. Cada celda resaltada es la evidencia automática del 
fallo.
 
 
 
Anexo 5. Despliegue del laboratorio.
 
  

===== PAGE 19 =====


pág. 17
 
 
 
Anexo 6. Pseudocódigo del riesgo de detección BOLA (Broken Object Level Authorization).
```

---

### `cmd/labtarget/main.go`
*Language: `go` | Tokens: ~144 | Lines: 20*

```go
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/chamaleon/audit-tool/internal/labtarget"
)

func main() {
	vulnerable := os.Getenv("LAB_SECURE") != "1"
	addr := "127.0.0.1:5000" // REGLA §2: SOLO localhost.
	log.Printf("[labtarget] laboratorio vulnerable=%v en %s (SOLO localhost)", vulnerable, addr)
	log.Println("[labtarget] ADVERTENCIA: servidor DELIBERADAMENTE VULNERABLE. No exponer fuera de localhost.")
	if err := http.ListenAndServe(addr, labtarget.NewMux(vulnerable)); err != nil {
		log.Fatal(err)
	}
}
```

---

### `cmd/audit/main.go`
*Language: `go` | Tokens: ~1,768 | Lines: 181*

```go
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/chamaleon/audit-tool/internal/engine"
	"github.com/chamaleon/audit-tool/internal/safeguards"
	"github.com/chamaleon/audit-tool/internal/wizard" // NUEVO
)

type cliConfig struct {
	target, spec, userA, userB, module, output, format string
	nonInteractive, iHaveAuthorization, intrusive      bool
	allowCIDR, failOn, baseline                        string
	dryRun, resume                                     bool
	wizard                                             bool // NUEVO
	seed                                               int64
	rate                                               float64
	maxRequests                                        int64
	maxDuration                                        time.Duration
	workers                                            int
	allowHost                                          string
}

func parseFlags(args []string) (*cliConfig, error) {
	fs := flag.NewFlagSet("chamaleon", flag.ContinueOnError)
	cfg := &cliConfig{}
	fs.StringVar(&cfg.target, "target", "", "URL objetivo autorizada")
	fs.StringVar(&cfg.spec, "spec", "", "OpenAPI: ruta local o URL (opcional)")
	fs.StringVar(&cfg.userA, "userA", "", "Usuario A (solo nombre; secreto por env)")
	fs.StringVar(&cfg.userB, "userB", "", "Usuario B (solo nombre; secreto por env)")
	fs.StringVar(&cfg.module, "module", "all", "bola|auth|misconfig|all")
	fs.StringVar(&cfg.output, "output", "reports", "Directorio de salida")
	fs.StringVar(&cfg.format, "format", "json", "json|html|sarif|junit|all (coma)")
	fs.BoolVar(&cfg.nonInteractive, "non-interactive", false, "Sin prompts (fail-closed)")
	fs.BoolVar(&cfg.iHaveAuthorization, "i-have-authorization", false, "Declaración explícita de autorización")
	fs.BoolVar(&cfg.intrusive, "intrusive", false, "Habilita checks intrusivos (BOLA, forja JWT, sonda login)")
	fs.StringVar(&cfg.allowCIDR, "allow-cidr", "", "Rangos autorizados explícitos (coma), p.ej. subred lab")
	fs.StringVar(&cfg.failOn, "fail-on", "low", "Umbral de severidad para exit 1: low|medium|high|critical|none")
	fs.StringVar(&cfg.baseline, "baseline", "", "findings.json previo para distinguir nuevos/conocidos")
	fs.BoolVar(&cfg.dryRun, "dry-run", false, "Muestra el plan sin tocar la red")
	fs.BoolVar(&cfg.resume, "resume", false, "Retoma desde checkpoint sin repetir")
	fs.Int64Var(&cfg.seed, "seed", 1, "Semilla reproducible")
	fs.Float64Var(&cfg.rate, "rate", 20, "Peticiones por segundo")
	fs.Int64Var(&cfg.maxRequests, "max-requests", 1000, "Máximo de peticiones")
	fs.DurationVar(&cfg.maxDuration, "max-duration", 2*time.Minute, "Duración máxima")
	fs.IntVar(&cfg.workers, "workers", 4, "Workers concurrentes (global=por-host)")
	fs.StringVar(&cfg.allowHost, "allow-host", "", "Dominios de prueba declarados (coma)")
	fs.BoolVar(&cfg.wizard, "wizard", false, "Asistente interactivo paso a paso (requiere TTY)") // NUEVO
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	// NUEVO: el asistente configura todo; combinaciones ambiguas se rechazan.
	if cfg.wizard {
		if cfg.nonInteractive {
			return nil, fmt.Errorf("--wizard no se combina con --non-interactive")
		}
		if cfg.target != "" {
			return nil, fmt.Errorf("--wizard pregunta el objetivo; no use --target")
		}
	} else if cfg.target == "" {
		return nil, fmt.Errorf("--target es obligatorio")
	}
	switch cfg.module {
	case "bola", "auth", "misconfig", "all":
	default:
		return nil, fmt.Errorf("--module inválido: %s", cfg.module)
	}
	switch cfg.failOn {
	case "low", "medium", "high", "critical", "none":
	default:
		return nil, fmt.Errorf("--fail-on inválido: %s", cfg.failOn)
	}
	return cfg, nil
}

func isTTY(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

func splitList(csv string) []string {
	var out []string
	for _, v := range strings.Split(csv, ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// pause evita que la ventana se cierre al instante tras un doble clic.
func pause() {
	if isTTY(os.Stdin) {
		fmt.Fprint(os.Stderr, "\nPresione Enter para cerrar la ventana...")
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
	}
}

func main() {
	// NUEVO: sin argumentos + TTY (doble clic del .exe) => asistente automático.
	autoWizard := len(os.Args) == 1 && isTTY(os.Stdin)
	var cfg *cliConfig
	if !autoWizard {
		var err error
		cfg, err = parseFlags(os.Args[1:])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error de configuración:", err)
			os.Exit(2)
		}
	}
	wizardMode := autoWizard || (cfg != nil && cfg.wizard)

	var opts engine.Options
	if wizardMode {
		// NUEVO: fail-closed (R9): el asistente exige terminal interactiva.
		if !isTTY(os.Stdin) {
			fmt.Fprintln(os.Stderr, "error: --wizard requiere una terminal interactiva; en CI use los flags")
			os.Exit(2)
		}
		var ok bool
		opts, ok = wizard.Run(os.Stdin, os.Stderr)
		if !ok {
			fmt.Fprintln(os.Stderr, "asistente cancelado; no se ejecutó ninguna prueba")
			pause()
			os.Exit(2)
		}
	} else {
		// Camino original por flags: idéntico al actual.
		nonInteractive := cfg.nonInteractive || !isTTY(os.Stdin)
		authorized := cfg.iHaveAuthorization || os.Getenv("CHAMALEON_AUTHORIZED") == "1"
		if isTTY(os.Stderr) { // solo en terminal: los logs de CI quedan limpios
			wizard.PrintLogo(os.Stderr)
		}
		acceptance, ok := safeguards.ConfirmBanner(os.Stderr, os.Stdin, cfg.target, nonInteractive, authorized)
		if !ok {
			fmt.Fprintln(os.Stderr, "autorización rechazada; ejecución abortada")
			os.Exit(2)
		}
		opts = engine.Options{
			Target: cfg.target, Spec: cfg.spec, Module: cfg.module, Output: cfg.output,
			Format: cfg.format, UserA: cfg.userA, UserB: cfg.userB, Seed: cfg.seed,
			RateRPS: cfg.rate, MaxRequests: cfg.maxRequests, MaxDuration: cfg.maxDuration,
			Acceptance: acceptance, Intrusive: cfg.intrusive, FailOn: cfg.failOn,
			DryRun: cfg.dryRun, Resume: cfg.resume, Baseline: cfg.baseline,
			AllowCIDRs: splitList(cfg.allowCIDR), Workers: cfg.workers, AllowHosts: splitList(cfg.allowHost),
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sig := make(chan os.Signal, 2)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sig
		fmt.Fprintln(os.Stderr, "interrupción: drenando, flush y checkpoint...")
		cancel()
		<-sig
		fmt.Fprintln(os.Stderr, "segunda interrupción: salida forzada")
		os.Exit(130)
	}()

	code, err := engine.Run(ctx, opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
	}
	if wizardMode { // NUEVO: cierre amigable para doble clic.
		fmt.Fprintf(os.Stderr, "\nReportes en: %s\n", opts.Output)
		pause()
	}
	os.Exit(code)
}
```

---

### `cmd/audit/main_test.go`
*Language: `go` | Tokens: ~357 | Lines: 43*

```go
package main

import "testing"

func TestParseFlagsRequiresTarget(t *testing.T) {
	if _, err := parseFlags([]string{}); err == nil {
		t.Fatal("debe exigir --target")
	}
}

func TestParseFlagsRejectsBadModule(t *testing.T) {
	if _, err := parseFlags([]string{"--target", "http://127.0.0.1:5000", "--module", "sqli"}); err == nil {
		t.Fatal("module inválido debe fallar")
	}
}

// R8/SEG-05: no existe flag de secreto; --password debe rechazarse.
func TestParseFlagsRejectsSecretFlag(t *testing.T) {
	if _, err := parseFlags([]string{"--target", "http://127.0.0.1:5000", "--password", "x"}); err == nil {
		t.Fatal("los secretos no pueden ir por flags")
	}
}

func TestParseFlagsRejectsBadFailOn(t *testing.T) {
	if _, err := parseFlags([]string{"--target", "http://127.0.0.1:5000", "--fail-on", "bogus"}); err == nil {
		t.Fatal("fail-on inválido debe fallar")
	}
}

// WIZ-06: --wizard no exige --target.
func TestParseFlagsWizardNeedsNoTarget(t *testing.T) {
	if _, err := parseFlags([]string{"--wizard"}); err != nil {
		t.Fatal("--wizard no debe exigir --target")
	}
}

// WIZ-07: --wizard + --non-interactive es contradictorio ⇒ fail-closed (R9).
func TestParseFlagsWizardRejectsNonInteractive(t *testing.T) {
	if _, err := parseFlags([]string{"--wizard", "--non-interactive"}); err == nil {
		t.Fatal("wizard + non-interactive debe fallar")
	}
}
```

---

