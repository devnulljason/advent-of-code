package main

import "testing"

func TestSimpleDistance(t *testing.T) {
	tests := []struct {
		program string
		want    int
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			if got := simpleDistance(tt.program); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestOptimalDistance(t *testing.T) {
	tests := []struct {
		program string
		want    int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}

	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			if got := optimalDistance(tt.program); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}
