// Package labtarget es un servidor DELIBERADAMENTE VULNERABLE para laboratorio.
// Se bindéa SOLO a 127.0.0.1 desde cmd/labtarget. Verifica JWT de verdad (HS256),
// acepta alg:none solo en modo vulnerable, modela propiedad de libros y expone
// login, lista de libros, _debug, .env y openapi.json.
package labtarget

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

// LabSecret es una clave PÚBLICA de laboratorio (no es un secreto real).
const LabSecret = "chamaleon-lab-secret"

type book struct{ Title, Owner, Secret string }

var labBooks = []book{
	{Title: "bookA", Owner: "user_a", Secret: "SECRET_A_BOOKA"},
	{Title: "bookB", Owner: "user_b", Secret: "SECRET_B_BOOKB"},
}

var labCreds = map[string]string{"user_a": "pass_a", "user_b": "pass_b"}
var (
	loginMu    sync.Mutex
	loginFails = map[string]int{}
)

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func issueToken(username string) string {
	h, _ := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	p, _ := json.Marshal(map[string]any{"username": username, "exp": time.Now().Add(time.Hour).Unix()})
	signing := b64(h) + "." + b64(p)
	mac := hmac.New(sha256.New, []byte(LabSecret))
	mac.Write([]byte(signing))
	return signing + "." + b64(mac.Sum(nil))
}

func verifyToken(tok string, vulnerable bool) (string, bool) {
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		return "", false
	}
	hb, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", false
	}
	pb, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", false
	}
	var h map[string]any
	if json.Unmarshal(hb, &h) != nil {
		return "", false
	}
	alg, _ := h["alg"].(string)
	if alg == "none" {
		// VULNERABILIDAD API2: acepta alg:none sin firma solo en modo vulnerable.
		if vulnerable && parts[2] == "" {
			var p map[string]any
			if json.Unmarshal(pb, &p) != nil {
				return "", false
			}
			u, _ := p["username"].(string)
			return u, u != ""
		}
		return "", false
	}
	if alg != "HS256" {
		return "", false
	}
	mac := hmac.New(sha256.New, []byte(LabSecret))
	mac.Write([]byte(parts[0] + "." + parts[1]))
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(sig, mac.Sum(nil)) {
		return "", false
	}
	var p map[string]any
	if json.Unmarshal(pb, &p) != nil {
		return "", false
	}
	u, _ := p["username"].(string)
	return u, u != ""
}

func bearer(r *http.Request) string {
	a := r.Header.Get("Authorization")
	if strings.HasPrefix(a, "Bearer ") {
		return strings.TrimPrefix(a, "Bearer ")
	}
	return ""
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// NewMux construye el laboratorio. vulnerable=true habilita alg:none, BOLA,
// _debug y .env; vulnerable=false los corrige (modo seguro para contraste).
func NewMux(vulnerable bool) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/users/v1/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method"})
			return
		}
		var in struct{ Username, Password string }
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad_json"})
			return
		}
		loginMu.Lock()
		if !vulnerable && loginFails[in.Username] >= 3 {
			loginMu.Unlock()
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "locked"})
			return
		}
		loginMu.Unlock()
		if pass, ok := labCreds[in.Username]; ok && pass == in.Password {
			loginMu.Lock()
			delete(loginFails, in.Username)
			loginMu.Unlock()
			writeJSON(w, http.StatusOK, map[string]string{"token": issueToken(in.Username)})
			return
		}
		loginMu.Lock()
		loginFails[in.Username]++
		loginMu.Unlock()
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_credentials"})
	})

	mux.HandleFunc("/users/v1/me", func(w http.ResponseWriter, r *http.Request) {
		u, ok := verifyToken(bearer(r), vulnerable)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_token"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"username": u, "role": "user"})
	})

	mux.HandleFunc("/books/v1/", func(w http.ResponseWriter, r *http.Request) {
		u, ok := verifyToken(bearer(r), vulnerable)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		title := strings.TrimPrefix(r.URL.Path, "/books/v1/")
		for _, b := range labBooks {
			if b.Title == title {
				// VULNERABILIDAD API1: en modo vulnerable no se valida el dueño.
				if !vulnerable && b.Owner != u {
					writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden"})
					return
				}
				writeJSON(w, http.StatusOK, map[string]string{"title": b.Title, "owner": b.Owner, "secret": b.Secret})
				return
			}
		}
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
	})

	mux.HandleFunc("/books/v1", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := verifyToken(bearer(r), vulnerable); !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		type item struct {
			BookTitle string `json:"book_title"`
			Owner     string `json:"owner"`
		}
		var list []item
		for _, b := range labBooks {
			list = append(list, item{BookTitle: b.Title, Owner: b.Owner})
		}
		writeJSON(w, http.StatusOK, map[string]any{"books": list})
	})

	mux.HandleFunc("/users/v1/_debug", func(w http.ResponseWriter, r *http.Request) {
		if !vulnerable {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", "*")
		writeJSON(w, http.StatusOK, []map[string]string{
			{"user": "user_a", "password": "pass_a"},
			{"user": "user_b", "password": "pass_b"},
		})
	})

	mux.HandleFunc("/.env", func(w http.ResponseWriter, r *http.Request) {
		if !vulnerable {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("DB_PASSWORD=labpass\nSECRET_KEY=labsecret\n"))
	})

	mux.HandleFunc("/openapi.json", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"openapi": "3.0.0",
			"paths": map[string]any{
				"/books/v1/{book_title}": map[string]any{"get": map[string]any{"parameters": []any{map[string]any{"in": "path", "name": "book_title"}}}},
				"/users/v1/me":           map[string]any{"get": map[string]any{}},
				"/users/v1/login":        map[string]any{"post": map[string]any{}},
				"/users/v1/_debug":       map[string]any{"get": map[string]any{}},
			},
		})
	})

	return mux
}
