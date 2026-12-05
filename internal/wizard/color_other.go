//go:build !windows

package wizard

import "os"

// Linux/macOS: las terminales entienden ANSI de forma nativa.
func enableANSI(*os.File) bool { return true }
