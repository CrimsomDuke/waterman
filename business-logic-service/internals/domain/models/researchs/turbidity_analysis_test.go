package models

import "testing"

func TestTurbidityAnalysisGetQualityStatus(t *testing.T) {
	cases := []struct {
		name     string
		ntu      float64
		expected string
	}{
		{"very clear", 0.5, "Agua muy clara, casi cristalina"},
		{"lower bound clear", 1.0, "Agua clara (Ideal para consumo humano)"},
		{"clear", 3.0, "Agua clara (Ideal para consumo humano)"},
		{"upper bound clear", 5.0, "Agua clara (Ideal para consumo humano)"},
		{"slightly turbid", 5.5, "Agua ligeramente turbia"},
		{"upper bound slightly turbid", 10.0, "Agua ligeramente turbia"},
		{"turbid", 20.0, "Agua turbia (No recomendable consumo directo)"},
		{"upper bound turbid", 50.0, "Agua turbia (No recomendable consumo directo)"},
		{"very turbid", 50.1, "Agua muy turbia (No apta para consumo)"},
		{"extreme", 999.0, "Agua muy turbia (No apta para consumo)"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			analysis := &TurbidityAnalysis{NTU: tc.ntu}
			if got := analysis.GetQualityStatus(); got != tc.expected {
				t.Errorf("NTU %f: expected %q, got %q", tc.ntu, tc.expected, got)
			}
		})
	}
}
