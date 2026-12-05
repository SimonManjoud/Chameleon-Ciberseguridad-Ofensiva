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
