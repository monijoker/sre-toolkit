package slo

import (
	"math"
	"testing"
)

func TestCalculate(t *testing.T) {
	tests := []struct {
		name          string
		target        float64
		total, errors float64
		want          float64
	}{
		{"untouched", 99.9, 1000000, 0, 1},
		{"half used", 99.9, 1000000, 500, 0.5},
		{"exhausted", 99.9, 1000000, 1000, 0},
		{"overspent", 99.0, 1000, 20, -1},
		{"no traffic", 99.9, 0, 0, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Calculate(tt.target, tt.total, tt.errors).Remaining
			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("Remaining = %v, want %v", got, tt.want)
			}
		})
	}
}
