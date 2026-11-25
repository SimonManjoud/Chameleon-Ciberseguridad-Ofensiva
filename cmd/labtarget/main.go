package main

import (
	"log"
	"net/http"
	"os"

	"github.com/chamaleon/audit-tool/internal/labtarget"
)

func main() {
	vulnerable := os.Getenv("LAB_SECURE") != "1"
	addr := "127.0.0.1:5000" // REGLA §2: SOLO localhost.
	log.Printf("[labtarget] laboratorio vulnerable=%v en %s (SOLO localhost)", vulnerable, addr)
	log.Println("[labtarget] ADVERTENCIA: servidor DELIBERADAMENTE VULNERABLE. No exponer fuera de localhost.")
	if err := http.ListenAndServe(addr, labtarget.NewMux(vulnerable)); err != nil {
		log.Fatal(err)
	}
}
