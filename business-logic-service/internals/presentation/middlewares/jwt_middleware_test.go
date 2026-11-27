package middlewares

import "testing"

func TestExtractBearerToken(t *testing.T) {
	cases := []struct {
		name     string
		header   string
		expected string
	}{
		{"valid bearer", "Bearer abc.def.ghi", "abc.def.ghi"},
		{"case-insensitive scheme", "bearer abc.def.ghi", "abc.def.ghi"},
		{"empty header", "", ""},
		{"missing token", "Bearer", ""},
		{"wrong scheme", "Basic abc.def.ghi", ""},
		{"extra spaces", "Bearer   abc.def.ghi", "abc.def.ghi"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := extractBearerToken(tc.header); got != tc.expected {
				t.Errorf("expected %q, got %q", tc.expected, got)
			}
		})
	}
}
