//go:build windows

package wizard

import (
	"bufio"
	"os"
	"syscall"
	"unsafe"
)

var (
	kernel32           = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleMode = kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode = kernel32.NewProc("SetConsoleMode")
)

const enableEchoInput = 0x0004

// readSecret desactiva el eco de la consola con la API de Windows (syscall es
// biblioteca estándar; no viola la prohibición de librerías externas).
func readSecret(f *os.File, r *bufio.Reader) (string, error) {
	h := uintptr(f.Fd())
	var mode uint32
	ok, _, _ := procGetConsoleMode.Call(h, uintptr(unsafe.Pointer(&mode)))
	if ok == 0 {
		return readPlain(r) // sin consola real: lectura normal
	}
	procSetConsoleMode.Call(h, uintptr(mode&^enableEchoInput))
	defer procSetConsoleMode.Call(h, uintptr(mode))
	return readPlain(r)
}
