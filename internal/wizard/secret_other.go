//go:build !windows && !linux

package wizard

import (
	"bufio"
	"os"
)

// Sin soporte de eco oculto con stdlib en esta plataforma: lectura normal.
// Para no mostrar el secreto, defínalo antes en CHAMALEON_PASSWORD_A/B.
func readSecret(f *os.File, r *bufio.Reader) (string, error) { return readPlain(r) }
