// Package metrics usa percentiles (nunca promedios) y reloj monotónico.
// Stdlib-only por precedencia del anteproyecto: percentiles sobre slice ordenado
// en lugar de HDR histogram. La cola interna se reporta separada de la latencia.
package metrics

import "sort"

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(p / 100 * float64(len(sorted)-1))
	return sorted[idx]
}

func Summarize(samples []float64) (p50, p95, p99 float64) {
	s := append([]float64(nil), samples...)
	sort.Float64s(s)
	return percentile(s, 50), percentile(s, 95), percentile(s, 99)
}
