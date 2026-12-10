package metrics

import (
	"math"
	"testing"
	"time"
)

func almostEqual(a, b, tolerance float64) bool {
	return math.Abs(a-b) <= tolerance
}

func TestCalculateThroughput(t *testing.T) {
	tests := []struct {
		name            string
		bytes           uint64
		duration        time.Duration
		wantMbps        float64
		wantMBPerSec    float64
		wantTotalConsMB float64
	}{
		{
			name:            "150 MB em 3 segundos equivale a 400 Mbps e 50 MB/s",
			bytes:           150_000_000,
			duration:        3 * time.Second,
			wantMbps:        400.0,
			wantMBPerSec:    50.0,
			wantTotalConsMB: 150.0,
		},
		{
			name:            "zero bytes zera taxas mas mantém consumo em MB",
			bytes:           0,
			duration:        2 * time.Second,
			wantMbps:        0.0,
			wantMBPerSec:    0.0,
			wantTotalConsMB: 0.0,
		},
		{
			name:            "duração zero evita divisão por zero",
			bytes:           50_000_000,
			duration:        0,
			wantMbps:        0.0,
			wantMBPerSec:    0.0,
			wantTotalConsMB: 50.0,
		},
		{
			name:            "duração negativa é tratada como inválida",
			bytes:           50_000_000,
			duration:        -1 * time.Second,
			wantMbps:        0.0,
			wantMBPerSec:    0.0,
			wantTotalConsMB: 50.0,
		},
	}

	const tol = 1e-6

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := CalculateThroughput(tc.bytes, tc.duration)

			if !almostEqual(got.Mbps, tc.wantMbps, tol) {
				t.Errorf("Mbps = %.6f, esperado %.6f", got.Mbps, tc.wantMbps)
			}
			if !almostEqual(got.MBPerSec, tc.wantMBPerSec, tol) {
				t.Errorf("MBPerSec = %.6f, esperado %.6f", got.MBPerSec, tc.wantMBPerSec)
			}
			if !almostEqual(got.TotalConsMB, tc.wantTotalConsMB, tol) {
				t.Errorf("TotalConsMB = %.6f, esperado %.6f", got.TotalConsMB, tc.wantTotalConsMB)
			}
		})
	}
}
