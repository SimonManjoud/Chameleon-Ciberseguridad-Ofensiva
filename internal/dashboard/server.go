package dashboard

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"strconv"
	"time"
)

const DefaultPort = 8080

//go:embed web
var assets embed.FS

type Server struct {
	http *http.Server
	done chan error
	URL  string
}

func Start(scan *Scan, port int) (*Server, error) {
	portText := strconv.Itoa(port)
	listener, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", portText))
	if err != nil {
		return nil, fmt.Errorf("dashboard en http://localhost:%s: %w", portText, err)
	}
	portText = strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
	s := &Server{
		http: &http.Server{Handler: handler(scan, portText), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: time.Minute},
		done: make(chan error, 1),
		URL:  "http://" + net.JoinHostPort("localhost", portText),
	}
	go func() {
		err := s.http.Serve(listener)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		s.done <- err
	}()
	return s, nil
}

func (s *Server) Close() error       { return s.http.Close() }
func (s *Server) Done() <-chan error { return s.done }

func handler(scan *Scan, port string) http.Handler {
	web, err := fs.Sub(assets, "web")
	if err != nil {
		panic(err) // embedded assets are checked at build time
	}
	files := http.FileServerFS(web)
	streams := make(chan struct{}, 8)
	mux := http.NewServeMux()
	mux.Handle("GET /{$}", files)
	mux.Handle("GET /style.css", files)
	mux.Handle("GET /app.js", files)
	mux.Handle("GET /chameleon.webp", files)
	mux.Handle("GET /chameleon-logo.webp", files)
	mux.HandleFunc("GET /events", func(w http.ResponseWriter, r *http.Request) {
		select {
		case streams <- struct{}{}:
			defer func() { <-streams }()
		default:
			http.Error(w, "Demasiadas conexiones al dashboard", http.StatusServiceUnavailable)
			return
		}
		stream(w, r, scan)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "localhost:"+port && r.Host != "127.0.0.1:"+port {
			http.Error(w, "El dashboard solo acepta el host local", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'; object-src 'none'")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		mux.ServeHTTP(w, r)
	})
}

func stream(w http.ResponseWriter, r *http.Request, scan *Scan) {
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	control := http.NewResponseController(w)
	write := func(data string) error {
		if err := control.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
			return err
		}
		if _, err := io.WriteString(w, data); err != nil {
			return err
		}
		if err := control.Flush(); err != nil {
			return err
		}
		return control.SetWriteDeadline(time.Time{})
	}
	var revision uint64
	var previous liveMetrics
	updates := time.NewTicker(350 * time.Millisecond)
	defer updates.Stop()
	keepalive := time.NewTicker(15 * time.Second)
	defer keepalive.Stop()
	for {
		data, next, err := scan.snapshot(revision)
		if err != nil {
			return
		}
		if data != nil && write("event: scan\ndata: "+string(data)+"\n\n") != nil {
			return
		}
		current := scan.metrics()
		if revision == 0 || current != previous {
			data, err := json.Marshal(current)
			if err != nil || write("event: metrics\ndata: "+string(data)+"\n\n") != nil {
				return
			}
			previous = current
		}
		revision = next
		select {
		case <-r.Context().Done():
			return
		case <-updates.C:
		case <-keepalive.C:
			if write(": keepalive\n\n") != nil {
				return
			}
		}
	}
}
