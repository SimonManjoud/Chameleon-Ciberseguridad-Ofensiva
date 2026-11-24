package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

// labtarget replica los endpoints vulnerables de VAmPI para pruebas locales.
// BINDING OBLIGATORIO: Solo escucha en 127.0.0.1 (Regla §2).
func main() {
	mux := http.NewServeMux()

	// API1: BOLA - GET /books/v1/{book_title}
	// El usuario A puede acceder al libro del usuario B si conoce el título
	mux.HandleFunc("/books/v1/", func(w http.ResponseWriter, r *http.Request) {
		token := extractToken(r)
		if token == "" {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		bookTitle := strings.TrimPrefix(r.URL.Path, "/books/v1/")
		// Simulación deliberadamente vulnerable: no valida dueño del libro
		resp := map[string]interface{}{
			"title":  bookTitle,
			"owner":  "user_b",
			"secret": fmt.Sprintf("SECRET_DATA_FOR_%s", strings.ToUpper(bookTitle)),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	// API2: Broken Auth - GET /users/v1/me
	// Acepta tokens válidos Y tokens forjados (alg:none)
	mux.HandleFunc("/users/v1/me", func(w http.ResponseWriter, r *http.Request) {
		token := extractToken(r)
		if token == "" {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		// Vulnerabilidad: acepta "alg_none_token" como válido
		if token == "valid_jwt_user_a" || token == "alg_none_token" {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{
				"user": "user_a",
				"role": "admin",
			})
			return
		}
		http.Error(w, `{"error":"invalid_token"}`, http.StatusUnauthorized)
	})

	// API8: Security Misconfiguration - GET /users/v1/_debug
	// Expone datos sensibles sin autenticación
	mux.HandleFunc("/users/v1/_debug", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Falta X-Content-Type-Options, CORS permisivo, etc.
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode([]map[string]string{
			{"user": "user_a", "password": "plaintext_pass_a"},
			{"user": "user_b", "password": "plaintext_pass_b"},
		})
	})

	addr := "127.0.0.1:5000"
	log.Printf("[labtarget] Iniciando entorno vulnerable de laboratorio en %s", addr)
	log.Println("[labtarget] ADVERTENCIA: Este servidor es DELIBERADAMENTE VULNERABLE.")
	log.Println("[labtarget] NUNCA exponga este puerto fuera de localhost.")

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("[labtarget] Error fatal: %v", err)
	}
}

func extractToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimPrefix(auth, "Bearer ")
	}
	return ""
}
