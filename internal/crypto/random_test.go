package crypto

import "testing"

func TestRandomInteger(t *testing.T) {
	tests := []struct {
		name string
		max  int
	}{
		{"small max", 1},
		{"medium max", 10},
		{"large max", 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i := 0; i < 100; i++ {
				n, err := RandomInteger(tt.max)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if n < 0 || n >= tt.max {
					t.Errorf("RandomInteger(%d) = %d, out of range", tt.max, n)
				}
			}
		})
	}
}
