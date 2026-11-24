package safeguards

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"time"
)

const bannerTpl = `============================================================
 Chamaleon — Auditor de Seguridad de APIs (OWASP API Top 10)
============================================================
ADVERTENCIA LEGAL Y ETICA

Esta herramienta realiza pruebas de seguridad ofensiva UNICAMENTE
sobre objetivos con autorizacion explicita. Las pruebas son de solo lectura.

El uso contra sistemas de terceros SIN autorizacion puede constituir delito
conforme a la Ley Especial contra los Delitos Informaticos de Venezuela
(Gaceta Oficial N.o 37.313 del 30/10/2001; Art. 6 y Art. 7).

Objetivo autorizado de esta ejecucion: %s
Modo de operacion: solo lectura / PoC

Al continuar, usted declara que:
(1) cuenta con autorizacion para auditar el objetivo;
(2) asume la responsabilidad legal del uso;
(3) usara los resultados con fines de defensa y mejora.

Esta aceptacion quedara registrada con fecha y hora.
------------------------------------------------------------
Acepta estas condiciones y confirma su autorizacion? [s/N]: `

// ConfirmBanner imprime el banner y devuelve la marca de tiempo de aceptación.
// nonInteractive=true exige aceptación programática previa (CI / make e2e).
func ConfirmBanner(out io.Writer, in io.Reader, target string, nonInteractive bool) (time.Time, bool) {
	fmt.Fprintf(out, bannerTpl, target)
	if nonInteractive {
		fmt.Fprintln(out, "[no-interactivo] aceptación registrada por configuración")
		return time.Now(), true
	}
	r := bufio.NewReader(in)
	line, err := r.ReadString('\n')
	if err != nil {
		return time.Time{}, false
	}
	ok := strings.EqualFold(strings.TrimSpace(line), "s")
	if ok {
		ts := time.Now()
		fmt.Fprintf(out, "Aceptacion registrada: %s\n", ts.Format(time.RFC3339))
		return ts, true
	}
	return time.Time{}, false
}
