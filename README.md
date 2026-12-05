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

## Dashboard en vivo

En Windows, abre `.\bin\chameleon.exe` desde PowerShell para ejecutar el asistente
con el dashboard. La página se abre mientras completas la configuración y muestra
el escaneo cuando respondes `s` a «¿Ejecutar la auditoría ahora?». Si el navegador
queda en segundo plano, usa la dirección que imprime `[dashboard]`. El asistente
intenta abrir `8080`, luego `8081` y finalmente un puerto local libre.

Para recompilar el ejecutable de Windows con el icono del camaleón, ejecuta
`go build -trimpath -o .\bin\chameleon.exe ./cmd/audit`. Si cambias el PNG del
icono en `cmd/audit/winres`, regenera los recursos con `go generate ./cmd/audit`
antes de compilar.

Con la API de laboratorio escuchando en `127.0.0.1:5000`, ejecuta este comando
desde la raíz del repositorio para iniciar la auditoría y generar el reporte HTML.

```powershell
go run ./cmd/audit --target http://127.0.0.1:5000 --module misconfig --serve --serve-port 8081 --rate 1 --format html --output ./reports-live
```

Confirma la autorización con `s` y abre [localhost:8081](http://localhost:8081).
El panel muestra el progreso, la matriz de respuestas por identidad, los hallazgos
y las métricas en vivo. El archivo `reports-live/report.html` queda disponible
al terminar la auditoría. El panel permanece abierto hasta **Ctrl+C**.

El puerto predeterminado de `--serve` es `8080`. Puedes cambiarlo con `--serve-port`.
El dashboard escucha solo en la interfaz local y usa SSE. Usa `--dry-run` por
separado para consultar el plan sin abrir el servidor.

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
