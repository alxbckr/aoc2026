package main

import "testing"

func TestPart1(t *testing.T) {
	got := solvePart1("input-demo.txt")
	want := Coord{x: 10185, y: 13797}
	if got != want {
		t.Errorf("Part 1 = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	got := solvePart2("input-demo.txt")
	want := 6
	if got != want {
		t.Errorf("Part 2 = %d, want %d", got, want)
	}
}
