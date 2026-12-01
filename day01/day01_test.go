package main

import "testing"

func TestPart1(t *testing.T) {
	got := solvePart1("input-demo.txt")
	want := 186276
	if got != want {
		t.Errorf("Part 1 = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	got := solvePart2("input-demo.txt")
	want := 193050
	if got != want {
		t.Errorf("Part 2 = %d, want %d", got, want)
	}
}
