package main

import "testing"

func TestScore(t *testing.T) {
	for _, v := range [][3]int{{95, 10, 100}, {10, -25, 0}, {45, -25, 20}, {44, -25, 19}} {
		if calculate(v[0], v[1]) != v[2] {
			t.Error(v)
		}
	}
}
