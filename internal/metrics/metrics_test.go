package metrics

import "testing"

func TestPercentiles(t *testing.T) {
	s := []float64{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}
	p50, p95, p99 := Summarize(s)
	if p50 != 50 || p95 != 90 || p99 != 90 {
		t.Fatalf("percentiles inesperados: %v %v %v", p50, p95, p99)
	}
}

func TestEmpty(t *testing.T) {
	a, b, c := Summarize(nil)
	if a != 0 || b != 0 || c != 0 {
		t.Fatal("vacío debe dar 0")
	}
}
