package main

import (
	"fmt"
	"os"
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

func findMinPatternLen(source string) int {
	if len(source) <= 1 {
		return len(source)
	}

	i := 0
	for i < len(source) {
		pattern := []byte(strings.Clone(source[:i+1]))
		found := true
		for j := i + 1; j < len(source); j += i + 1 {
			for c := 0; c < len(pattern); c++ {
				sourceIdx := j + c
				if sourceIdx >= len(source) {
					break
				}
				if pattern[c] == '?' && source[sourceIdx] == '?' {
					continue
				} else if pattern[c] == '?' {
					pattern[c] = source[sourceIdx]
				} else if source[sourceIdx] == '?' {
					continue

				} else if pattern[c] != source[sourceIdx] {
					found = false
					break
				}
			}
			if !found {
				break
			}
		}
		if found {
			return len(pattern)
		}
		i++
	}
	return len(source)
}

func solvePart1(filename string) int {
	ans := 0

	lines := parseFile(filename)

	start := time.Now()
	for _, line := range lines {
		ans += findMinPatternLen(line)
	}

	fmt.Println("Part 1 took: ", time.Since(start))
	return ans
}

func solvePart2(filename string) int {
	ans := 0

	lines := parseFile(filename)

	start := time.Now()
	tmp := ""
	for _, line := range lines {
		tmp += strings.TrimSpace(line)
	}
	ans = findMinPatternLen(tmp)
	fmt.Println("Part 2 took: ", time.Since(start))
	return ans
}

func main() {
	fmt.Println("Answer for part 1:", solvePart1("input.txt"))
	fmt.Println("Answer for part 2:", solvePart2("input.txt"))
}
