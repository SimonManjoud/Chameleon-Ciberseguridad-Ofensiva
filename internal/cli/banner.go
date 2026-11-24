package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

const ethicalBanner = `
============================================================
 Chamaleon — Auditoría Ofensiva de APIs (OWASP API Top 10)
============================================================
ADVERTENCIA LEGAL Y ÉTICA

Esta herramienta realiza pruebas de auditoría ofensiva UNICAMENTE 
sobre objetivos para los que usted posee autorización explícita.
Las pruebas son de solo lectura / PoC no destructivo.

El uso contra sistemas de terceros SIN autorización puede constituir
delito conforme a la Ley Especial contra los Delitos Informáticos
de Venezuela (Gaceta Oficial N.o 37.313 del 30/10/2001).

Objetivo autorizado de esta ejecución: %s
Modo de operación: Solo lectura / Confirmación diferencial

Al continuar, usted declara que:
(1) Cuenta con autorización para auditar el objetivo.
(2) Asume la responsabilidad legal del uso de la herramienta.
(3) Usará los resultados con fines de defensa y mejora.

Esta aceptación quedará registrada con fecha y hora.
------------------------------------------------------------
¿Acepta estas condiciones y confirma su autorización? [s/N]: `

// ConfirmEthics imprime el banner y espera confirmación explícita.
// En modo --non-interactive o CI, debe usarse AcceptEthicsProgrammatically.
func ConfirmEthics(target string) (bool, error) {
	fmt.Fprintf(os.Stderr, ethicalBanner, target)

	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return false, fmt.Errorf("error leyendo entrada: %w", err)
	}

	accepted := strings.TrimSpace(strings.ToLower(input)) == "s"
	if accepted {
		fmt.Fprintf(os.Stderr, "[✓] Autorización aceptada a las %s\n\n", time.Now().Format(time.RFC3339))
	} else {
		fmt.Fprintln(os.Stderr, "[✗] Ejecución abortada por falta de autorización ética.")
	}

	return accepted, nil
}
