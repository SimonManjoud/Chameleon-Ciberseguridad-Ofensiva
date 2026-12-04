//go:build linux

package wizard

import (
	"bufio"
	"os"
	"syscall"
	"unsafe"
)

// readSecret desactiva ECHO vía termios (ioctl con syscall, stdlib).
func readSecret(f *os.File, r *bufio.Reader) (string, error) {
	fd := f.Fd()
	var old syscall.Termios
	if err := ioctlTermios(fd, syscall.TCGETS, &old); err != nil {
		return readPlain(r)
	}
	noEcho := old
	noEcho.Lflag &^= syscall.ECHO
	if err := ioctlTermios(fd, syscall.TCSETS, &noEcho); err != nil {
		return readPlain(r)
	}
	defer func() { _ = ioctlTermios(fd, syscall.TCSETS, &old) }()
	return readPlain(r)
}

func ioctlTermios(fd, req uintptr, t *syscall.Termios) error {
	_, _, errno := syscall.Syscall6(syscall.SYS_IOCTL, fd, req, uintptr(unsafe.Pointer(t)), 0, 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}
