package main

import "testing"

func TestPart1(t *testing.T) {
	got := solvePart1("input-demo.txt")
	want := 16
	if got != want {
		t.Errorf("Part 1 = %d, want %d", got, want)
	}
}

func TestPart1Instructions(t *testing.T) {
	got := solveInstructionsP1("roygbv")
	want := 11
	if got != want {
		t.Errorf("Part 1 = %d, want %d", got, want)
	}

	got = solveInstructionsP1("vbgyor")
	want = 30
	if got != want {
		t.Errorf("Part 1 = %d, want %d", got, want)
	}

	got = solveInstructionsP1("vvvvvv")
	want = 35
	if got != want {
		t.Errorf("Part 1 = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	got := solvePart2("input-demo-2.txt")
	want := 32
	if got != want {
		t.Errorf("Part 2 = %d, want %d", got, want)
	}
}

func TestPart2Instructions(t *testing.T) {
	got := solveInstructionsP2("vrvbvg")
	want := 33
	if got != want {
		t.Errorf("Part 1 = %d, want %d", got, want)
	}

	got = solveInstructionsP2("groovyyoyo")
	want = 55
	if got != want {
		t.Errorf("Part 1 = %d, want %d", got, want)
	}

	got = solveInstructionsP2("roygbvroygbvroygbv")
	want = 103
	if got != want {
		t.Errorf("Part 1 = %d, want %d", got, want)
	}
}
