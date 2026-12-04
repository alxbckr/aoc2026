package main

import "testing"

func TestFindMinLen(t *testing.T) {
	cases := []struct {
		str  string
		want int
	}{
		{"rgbr", 3},
		{"rrr", 1},
		{"rgbrg", 3},
		{"rgbrgb", 3},
		{"rgbrgbr", 3},
		{"?rv", 2},
		{"o??v???y", 5},
		{"??bg?v??", 4},
		{"??b?????", 1},
		{"rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r", 16},
	}
	for _, c := range cases {
		got := findMinPatternLen(c.str)
		if got != c.want {
			t.Errorf("find %s = %d, want %d", c.str, got, c.want)
		}
	}
}

func TestPart1(t *testing.T) {
	got := solvePart1("input-demo.txt")
	want := 16
	if got != want {
		t.Errorf("Part 1 = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	got := solvePart2("input-demo-2.txt")
	want := 16
	if got != want {
		t.Errorf("Part 2 = %d, want %d", got, want)
	}
}
