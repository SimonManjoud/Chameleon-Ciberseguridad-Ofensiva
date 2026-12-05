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
