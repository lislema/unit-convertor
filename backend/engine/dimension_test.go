package engine

import "testing"

func TestSameDimension(t *testing.T) {
	tests := []struct {
		name string
		a    Dimension
		b    Dimension
		want bool
	}{
		{
			name: "same dimensions",
			a:    Dimension{L: 1, M: 0, T: 0, I: 0, Theta: 0},
			b:    Dimension{L: 1, M: 0, T: 0, I: 0, Theta: 0},
			want: true,
		},
		{
			name: "different length",
			a:    Dimension{L: 1, M: 0, T: 0, I: 0, Theta: 0},
			b:    Dimension{L: 0, M: 0, T: 0, I: 0, Theta: 0},
			want: false,
		},
		{
			name: "different mass",
			a:    Dimension{L: 0, M: 1, T: 0, I: 0, Theta: 0},
			b:    Dimension{L: 0, M: 0, T: 0, I: 0, Theta: 0},
			want: false,
		},
		{
			name: "different time",
			a:    Dimension{L: 0, M: 0, T: 1, I: 0, Theta: 0},
			b:    Dimension{L: 0, M: 0, T: 0, I: 0, Theta: 0},
			want: false,
		},
		{
			name: "different current",
			a:    Dimension{L: 0, M: 0, T: 0, I: 1, Theta: 0},
			b:    Dimension{L: 0, M: 0, T: 0, I: 0, Theta: 0},
			want: false,
		},
		{
			name: "different temperature",
			a:    Dimension{L: 0, M: 0, T: 0, I: 0, Theta: 1},
			b:    Dimension{L: 0, M: 0, T: 0, I: 0, Theta: 0},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SameDimension(tt.a, tt.b); got != tt.want {
				t.Errorf("SameDimension() = %v, want %v", got, tt.want)
			}
		})
	}
}
