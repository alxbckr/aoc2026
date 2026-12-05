package main

import (
	"reflect"
	"testing"
)

func TestParseButtonStr(t *testing.T) {
	cases := []struct {
		inp  string
		want []Button
	}{
		{"[9] [*9] [/2] [1->9] [oct] [bksp]", []Button{
			{kind: Input, value: 9},
			{kind: Mutliply, value: 9},
			{kind: Divide, value: 2},
			{kind: Replace, value: 1, valueTo: 9},
			{kind: Oct},
			{kind: Backspace}}},
	}
	for _, c := range cases {
		got := parseButtonString(c.inp)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("Parse(%v) = %v, want %v", c.inp, got, c.want)
		}
	}
}

func TestPart1(t *testing.T) {
	got := solvePart1("input-demo.txt")
	want := 4268
	if got != want {
		t.Errorf("Part 1 = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	got := solvePart2("input-demo.txt")
	want := 35332647
	if got != want {
		t.Errorf("Part 2 = %d, want %d", got, want)
	}
}
