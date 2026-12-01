package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type elementFrequency struct {
	element, frequency int
}

func parseFile(filename string) []int {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	content := string(data)
	lines := strings.Split(content, "\n")

	numbers := make([]int, 0)
	for _, line := range lines {
		n, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		numbers = append(numbers, n)
	}
	return numbers
}

func solvePart1(filename string) int {
	numbers := parseFile(filename)
	sort.Ints(numbers)

	freq := make([]elementFrequency, 0)
	freqN := 0
	prevN := numbers[0]
	for _, n := range numbers {
		if n == prevN {
			freqN++
		} else {
			freq = append(freq, elementFrequency{prevN, freqN})
			prevN = n
			freqN = 1
		}
	}
	freq = append(freq, elementFrequency{prevN, freqN})

	sort.Slice(freq, func(i, j int) bool { return freq[i].frequency > freq[j].frequency })

	ans := freq[0].element * freq[1].element * freq[2].element
	return ans
}

func solvePart2(filename string) int {
	numbers := parseFile(filename)
	sort.Ints(numbers)

	freq := make([]elementFrequency, 0)
	freqN := 0
	prevN := numbers[0]
	for _, n := range numbers {
		if n == prevN {
			freqN++
		} else {
			freq = append(freq, elementFrequency{prevN, freqN})
			prevN = n
			freqN = 1
		}
	}
	freq = append(freq, elementFrequency{prevN, freqN})

	sort.Slice(freq, func(i, j int) bool { return freq[i].frequency < freq[j].frequency })

	ans := freq[0].element * freq[1].element * freq[2].element
	return ans
}

func main() {
	start := time.Now()
	fmt.Println("Answer for part 1:", solvePart1("input.txt"))
	fmt.Println("Elapsed:", time.Since(start))
	start = time.Now()
	fmt.Println("Answer for part 2:", solvePart2("input.txt"))
	fmt.Println("Elapsed:", time.Since(start))
}
