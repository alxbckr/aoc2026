package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

type buttonType int

const (
	Input buttonType = iota
	Mutliply
	Divide
	Replace
	Oct
	Backspace
)

type Button struct {
	kind    buttonType
	value   int
	valueTo int
}

func parseButtonString(s string) []Button {
	parts := strings.Split(s, " ")
	buttons := make([]Button, 0)
	for _, b := range parts {
		if b[1] == '*' {
			buttons = append(buttons, Button{kind: Mutliply, value: int(b[2] - '0')})
		} else if b[1] == '/' {
			buttons = append(buttons, Button{kind: Divide, value: int(b[2] - '0')})
		} else if b[1] == 'o' {
			buttons = append(buttons, Button{kind: Oct, value: 0})
		} else if b[1] == 'b' {
			buttons = append(buttons, Button{kind: Backspace, value: 0})
		} else if len(b) == 6 {
			buttons = append(buttons, Button{kind: Replace, value: int(b[1] - '0'), valueTo: int(b[4] - '0')})
		} else {
			buttons = append(buttons, Button{kind: Input, value: int(b[1] - '0')})
		}
	}
	return buttons
}

func modifyValue(input int, b Button) int {
	switch b.kind {
	case Input:
		if input == 0 {
			return b.value
		} else {
			return input*10 + b.value
		}
	case Mutliply:
		return input * b.value
	case Divide:
		return input / b.value
	case Replace:
		inpStr := strconv.Itoa(input)
		res, _ := strconv.Atoi(strings.ReplaceAll(inpStr, strconv.Itoa(b.value), strconv.Itoa(b.valueTo)))
		return res
	case Oct:
		res, _ := strconv.Atoi(fmt.Sprintf("%o", input))
		return res
	case Backspace:
		return input / 10
	}
	return 0
}

func parseFile(filename string) []Button {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	content := string(data)
	return parseButtonString(content)
}

func iterateButtons(pressed []Button, buttons []Button, curValue int, numbers map[int]struct{}) {
	numbers[curValue] = struct{}{}
	if len(pressed) == 3 {
		return
	}

	for _, b := range buttons {
		iterateButtons(append(pressed, b), buttons, modifyValue(curValue, b), numbers)
	}
}

func iterateButtons2(pressed []Button, buttons []Button, curValue int, seen map[int][]Button, numbers map[int]struct{}) {
	numbers[curValue] = struct{}{}

	for _, b := range buttons {
		mod := modifyValue(curValue, b)
		if mod > 9999 {
			mod = curValue
		}

		seenButtons, valueSeen := seen[curValue]
		if !valueSeen {
			seen[curValue] = make([]Button, 0)
		} else {
			if slices.Contains(seenButtons, b) {
				continue
			}
		}
		seen[curValue] = append(seen[curValue], b)
		iterateButtons2(append(pressed, b), buttons, mod, seen, numbers)
	}
}

func solvePart1(filename string) int {
	buttons := parseFile(filename)
	start := time.Now()

	numbers := make(map[int]struct{}, 0)
	iterateButtons(make([]Button, 0), buttons, 0, numbers)

	ans := 0
	for k := range numbers {
		ans += k
	}

	fmt.Println("Part 1 took: ", time.Since(start))
	return ans
}

func solvePart2(filename string) int {
	buttons := parseFile(filename)
	start := time.Now()

	numbers := make(map[int]struct{}, 0)
	seen := make(map[int][]Button, 0)
	iterateButtons2(make([]Button, 0), buttons, 0, seen, numbers)

	ans := 0
	for k := range numbers {
		ans += k
	}

	fmt.Println("Part 2 took: ", time.Since(start))
	return ans
}

func main() {
	fmt.Println("Answer for part 1:", solvePart1("input.txt"))
	fmt.Println("Answer for part 2:", solvePart2("input.txt"))
}
