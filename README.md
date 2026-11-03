# Chameleon

> Auditor de seguridad de APIs por línea de comandos — OWASP API Security Top 10 (2023).
> Proyecto académico de **Ciberseguridad Ofensiva** — UCAB · Grupo 3.

Chameleon adopta **varias identidades a la vez** contra una API de laboratorio y
**compara las respuestas** para delatar fallos de autorización, autenticación y
configuración. De esa comparación (el *motor diferencial*) deduce tres
vulnerabilidades del OWASP API Security Top 10 (2023) y, por cada hallazgo,
propone su mitigación y una regla de detección.

## Vulnerabilidades cubiertas
- **API1:2023 — Broken Object Level Authorization (BOLA)** · CWE-639
- **API2:2023 — Broken Authentication** (JWT) · CWE-347 / CWE-287
- **API8:2023 — Security Misconfiguration** · CWE-16 / CWE-942

## Principio de diseño
Un único **motor diferencial**: la misma petición se lanza como `anónimo`,
`usuario A`, `usuario B` y `token falsificado`; la celda anómala de la matriz
`endpoint × identidad` es la evidencia del fallo.

## Stack
- **Go (solo biblioteca estándar).** Sin librerías externas, sin código heredado
  y sin llamadas a otras herramientas (requisito del enunciado). HTTP con
  `net/http`, JWT con `crypto/*` + `encoding/base64`, concurrencia con
  `goroutines`/`sync`/`context`, CLI con `flag`, reportes con `encoding/json`
  y `html/template`, integridad de evidencia con `crypto/sha256`.
- Resultado: un **binario estático único**.

## Uso (previsto)
```
chameleon --target http://127.0.0.1:5000 \
          --spec http://127.0.0.1:5000/openapi.json \
          --userA alice:pass --userB bob:pass \
          --module all --format json,html --output ./reportes
```
Argumentos: `--target`, `--spec`, `--userA`, `--userB`, `--module`
(`bola|auth|misconfig|all`), `--output`, `--format` (`json|html`), `--yes`.

## Ética y uso responsable
Esta herramienta es **exclusivamente académica** y se ejecuta **solo contra
objetivos autorizados de laboratorio** (`127.0.0.1`, subred del laboratorio o
dominio de prueba declarado). Lee [`SECURITY.md`](SECURITY.md) y el
[acta de código ético](docs/etica/acta-codigo-etico.md) antes de usarla.

## Equipo (Grupo 3)
Simón Manjoud · Ángel Godón · Axander Chavarri · Gerhard Castro.
