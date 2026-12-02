package evidence

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/chamaleon/audit-tool/internal/core"
)

type NDSink struct {
	mu sync.Mutex
	f  *os.File
}

func NewSink(path string) (*NDSink, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	return &NDSink{f: f}, nil
}

func (s *NDSink) Write(_ context.Context, f core.Finding) error {
	b, err := json.Marshal(f)
	if err != nil {
		return err
	}
	b = append(b, '\n')
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.f.Write(b); err != nil {
		return err
	}
	return s.f.Sync() // crash-safe (R5)
}

func (s *NDSink) Flush() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.f.Sync()
}

func (s *NDSink) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.f.Close()
}

// ReadFindings arma el reporte LEYENDO el NDJSON (R2) y deduplica por clave
// estable: un crash entre Write y checkpoint no debe duplicar hallazgos.
func ReadFindings(path string) ([]core.Finding, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []core.Finding
	seen := map[string]bool{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var fd core.Finding
		if err := json.Unmarshal(line, &fd); err != nil {
			return nil, fmt.Errorf("NDJSON corrupto: %w", err)
		}
		key := fd.DedupKey()
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, fd)
	}
	return out, sc.Err()
}

// WriteNDJSON reescribe el NDJSON canónico (ordenado y deduplicado) de forma
// atómica: temp + rename, con el archivo cerrado antes del rename (Windows).
func WriteNDJSON(path string, findings []core.Finding) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	for _, fd := range findings {
		b, err := json.Marshal(fd)
		if err != nil {
			f.Close()
			return err
		}
		if _, err := w.Write(append(b, '\n')); err != nil {
			f.Close()
			return err
		}
	}
	if err := w.Flush(); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
