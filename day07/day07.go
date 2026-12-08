package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Location struct {
	x, y, dx, dy int
	ref1, ref2   string
}

func parseFile(filename string) []string {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	content := string(data)
	return strings.Split(content, "\n")
}

func parseLocation(input []string) map[string]Location {
	locations := map[string]Location{}
	for _, s := range input {
		parts := strings.Split(s, " ")

		if len(parts) == 6 { // between a and b
			locations[parts[0]] = Location{ref1: parts[3], ref2: parts[5]}
		} else if len(parts) == 5 { // dx, dy from x
			delta := strings.Split(parts[2], ",")
			dx, _ := strconv.Atoi(delta[0])
			dy, _ := strconv.Atoi(delta[1])
			locations[parts[0]] = Location{dx: dx, dy: dy, ref1: parts[4]}
		} else {
			c := strings.Split(parts[3], ",")
			x, _ := strconv.Atoi(c[0])
			y, _ := strconv.Atoi(c[1])
			locations[parts[0]] = Location{x: x, y: y}
		}
	}
	return locations
}

type Frame struct {
	id            string
	childsVisited bool
}

type Coord struct {
	x, y int
}

func dfs(input map[string]Location, start string) Coord {

	stack := []Frame{{id: start}}
	coords := map[string]Coord{}
	visited := map[string]bool{}

	for len(stack) > 0 {
		node := &stack[len(stack)-1]

		ref1 := input[node.id].ref1
		ref2 := input[node.id].ref2
		if ref1 != "" && !visited[ref1] {
			stack = append(stack, Frame{id: ref1})
			visited[ref1] = true
			if ref2 == "" {
				node.childsVisited = true
			}
			continue
		}
		if ref2 != "" && !visited[ref2] {
			stack = append(stack, Frame{id: ref2})
			visited[ref2] = true
			node.childsVisited = true
			continue
		}

		if ref1 == "" && ref2 == "" {
			coords[node.id] = Coord{x: input[node.id].x, y: input[node.id].y}
		} else if ref1 != "" && ref2 == "" {
			refCoord := coords[ref1]
			coords[node.id] = Coord{x: refCoord.x + input[node.id].dx, y: refCoord.y + input[node.id].dy}
		} else {
			refCoord1 := coords[ref1]
			refCoord2 := coords[ref2]
			coords[node.id] = Coord{x: (refCoord1.x + refCoord2.x) / 2, y: (refCoord1.y + refCoord2.y) / 2}
		}

		stack = stack[:len(stack)-1]
	}

	return coords[start]
}

func solvePart1(filename string) Coord {
	lines := parseFile(filename)
	loc := parseLocation(lines)

	start := time.Now()
	res := dfs(loc, "SHOVEL")

	fmt.Println("Part 1 took: ", time.Since(start))
	return res
}

func solvePart2(filename string) int {
	ans := 0

	start := time.Now()
	fmt.Println("Part 2 took: ", time.Since(start))
	return ans
}

func main() {
	fmt.Println("Answer for part 1:", solvePart1("input.txt"))
	fmt.Println("Answer for part 2:", solvePart2("input.txt"))
}
