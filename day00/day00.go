package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func parseFile(filename string) []string {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	content := string(data)
	return strings.Split(content, "\n")
}

func solvePart1(filename string) int {
	ans := 0

	lines := parseFile(filename)

	start := time.Now()
	for _, line := range lines {
		n, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		ans += n
	}

	fmt.Println("Part 1 took: ", time.Since(start))
	return ans
}

func solvePart2(filename string) int {
	ans := 0

	lines := parseFile(filename)

	start := time.Now()
	for _, line := range lines {
		n, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		ans += n
	}

	fmt.Println("Part 2 took: ", time.Since(start))
	return ans
}

func main() {
	fmt.Println("Answer for part 1:", solvePart1("input.txt"))
	fmt.Println("Answer for part 2:", solvePart2("input.txt"))
}
