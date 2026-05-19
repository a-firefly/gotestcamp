package coordinate_test

import (
	"testing"

	"github.com/a-firefly/gotestcamp/coord"
)

func TestAddPoint(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		p1   coordinate.Point
		p2   coordinate.Point
		want coordinate.Point
	}{
		{
			name: "normal",
			p1:   coordinate.Point{1, 2},
			p2:   coordinate.Point{3, 4},
			want: coordinate.Point{4, 6},
		},
		{
			name: "zero + normal",
			p1:   coordinate.Point{0, 0},
			p2:   coordinate.Point{3, 4},
			want: coordinate.Point{3, 4},
		},
		{
			name: "zero + zero",
			p1:   coordinate.Point{0, 0},
			p2:   coordinate.Point{0, 0},
			want: coordinate.Point{0, 0},
		},
		{
			name: "circle",
			p1:   coordinate.Point{1, 2},
			p2:   coordinate.Point{-1, -2},
			want: coordinate.Point{0, 0},
		},
		{
			name: "same",
			p1:   coordinate.Point{1, 2},
			p2:   coordinate.Point{1, 2},
			want: coordinate.Point{2, 4},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := coordinate.AddPoint(tt.p1, tt.p2)
			if got != tt.want {
				t.Errorf("AddPoint(%v, %v) = %v, want %v", tt.p1, tt.p2, got, tt.want)
			}
		})
	}
}

func BenchmarkAddPoint(b *testing.B) {
	for b.Loop() {
		coordinate.AddPoint(coordinate.Point{1, 2}, coordinate.Point{3, 4})
	}
}
