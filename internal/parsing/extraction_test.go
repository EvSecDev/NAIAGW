package parsing

import (
	"reflect"
	"testing"
)

func TestExtractAllIPv4(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			"plain ips",
			"connect to 192.168.1.1 and 10.0.0.1",
			[]string{"192.168.1.1", "10.0.0.1"},
		},
		{
			"with cidr",
			" routes 10.0.0.0/8 and 172.16.0.1/16",
			[]string{"10.0.0.0/8", "172.16.0.1/16"},
		},
		{
			"mixed valid invalid",
			"bad 999.999.999.999 good 8.8.8.8",
			[]string{"8.8.8.8"},
		},
		{
			"none",
			"hello world",
			nil,
		},
		{
			"empty",
			"",
			nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExtractAllIPv4(tt.input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ExtractAllIPv4(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
