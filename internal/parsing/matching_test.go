package parsing

import (
	"testing"
)

func TestIsBase64(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"valid base64", "SGVsbG8=", true},
		{"valid base64 no padding", "SGVsbG8", false}, // StdEncoding requires padding
		{"invalid characters", "hello!!", false},
		{"empty string", "", true}, // DecodeString("") returns nil error
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsBase64(tt.input)
			if got != tt.want {
				t.Errorf("IsBase64(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestIsHTTPSURL(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"valid https", "https://example.com", true},
		{"uppercase https", "HTTPS://example.com", true},
		{"http only", "http://example.com", false},
		{"no scheme", "example.com", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsHTTPSURL(tt.input)
			if got != tt.want {
				t.Errorf("IsHTTPSURL(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestIsIPv4(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"valid ipv4", "192.168.1.1", true},
		{"loopback", "127.0.0.1", true},
		{"ipv6", "::1", false},
		{"invalid ipv4", "999.999.999.999", false},
		{"hostname", "example.com", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsIPv4(tt.input)
			if got != tt.want {
				t.Errorf("IsIPv4(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestIsPort(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"valid low port", "1", true},
		{"valid high port", "65535", true},
		{"zero", "0", false},
		{"too high", "70000", false},
		{"negative", "-1", false},
		{"not number", "abc", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsPort(tt.input)
			if got != tt.want {
				t.Errorf("IsPort(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
