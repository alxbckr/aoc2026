package main

import (
	"fmt"
	"os"
	"time"
)

func symToInt(a rune) int {
	switch a {
	case 'r':
		return 0
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	}
	return 0
}

func parseFile(filename string) string {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}

	return string(data)
}

func convToInstructions(content string) []int {
	res := make([]int, 0)
	for _, c := range content {
		res = append(res, symToInt(c))
	}
	return res
}

func calcDist(p1, p2 int) int {
	if p2 > p1 {
		return p2 - p1
	}
	return 6 - p1 + p2
}

func solveInstructionsP1(input string) int {
	instructions := convToInstructions(input)
	ans := 0
	prevInstr := 0
	for _, instr := range instructions {
		ans += calcDist(prevInstr, instr)
		prevInstr = instr
	}
	return ans
}

func findOptimalInstr(prevInstr int, instrCounts []int) int {

	dist := 0
	optimalInstr := -1
	for instr, count := range instrCounts {
		if count == 0 {
			continue
		}
		if calcDist(prevInstr, instr) > dist {
			dist = calcDist(prevInstr, instr)
			optimalInstr = instr
		}
	}
	return optimalInstr
}

func solveInstructionsP2(input string) int {
	instructions := convToInstructions(input)

	instrCounts := make([]int, 6)
	for _, instr := range instructions {
		instrCounts[instr]++
	}

	ans := 0
	prevInstr := 0
	for {
		nextInstr := findOptimalInstr(prevInstr, instrCounts)
		if nextInstr == -1 {
			break
		}
		instrCounts[nextInstr]--
		ans += calcDist(prevInstr, nextInstr)
		prevInstr = nextInstr
	}

	return ans
}

func solvePart1(filename string) int {
	input := parseFile(filename)
	start := time.Now()
	ans := solveInstructionsP1(input)
	fmt.Println("Part 1 took:", time.Since(start))
	return ans
}

func solvePart2(filename string) int {
	input := parseFile(filename)
	start := time.Now()
	ans := solveInstructionsP2(input)
	fmt.Println("Part 2 took:", time.Since(start))
	return ans
}

func main() {
	fmt.Println("Answer for part 1:", solvePart1("input.txt"))
	fmt.Println("Answer for part 2:", solvePart2("input.txt"))
}
