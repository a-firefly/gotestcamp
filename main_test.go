package main

import "testing"

func TestAddInt(t *testing.T) {
	testCases := []struct {
		name       string
		x, y, want int
	}{
		{"Positive", 1, 2, 3},
		{"Circle", -2, 2, 0},
		{"Zero", 0, 0, 0},
		{"Negative", -2, -3, -5},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := AddInt(tc.x, tc.y)
			if got != tc.want {
				t.Errorf("addInt(%d, %d): got %d, want %d\n", tc.x, tc.y, got, tc.want)
			}
		})
	}
}

func TestAddString(t *testing.T) {
	testCases := []struct {
		name       string
		x, y, want string
	}{
		{"Normal", "Hello ", "World", "Hello World"},
		{"Empty", "", "World", "World"},
		{"Space", " ", "World", " World"},
		{"AllSpace", " ", " ", "  "},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := AddString(tc.x, tc.y)
			if got != tc.want {
				t.Errorf("addString(%s, %s): got %s, want: %s\n", tc.x, tc.y, got, tc.want)
			}
		})
	}
}
