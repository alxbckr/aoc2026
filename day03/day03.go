package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type coord struct {
	x, y int
}

func parseFile(filename string) [][]rune {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}

	res := make([][]rune, 0)
	content := string(data)
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		runes := []rune(line)
		res = append(res, runes)
	}
	return res
}

func countTrees(grid [][]rune) int {
	countTrees := 0
	for y, line := range grid {
		for x, point := range line {
			if point == '.' {
				continue
			}
			size := 1
			for y+size < len(grid) && x+size < len(grid[y]) {
				if grid[y+size][x] == '#' && grid[y][x+size] == '#' && grid[y+size][x+size] == '#' {
					countTrees++
				}
				size++
			}
		}
	}

	return countTrees
}

func calcRotatedPoints(size, rotation, x0, y0, gridSize, rowSize int, points []coord) bool {
	points[0] = coord{x0 + size - rotation, y0 + rotation}
	points[1] = coord{points[0].x - rotation, points[0].y + size - rotation}
	points[2] = coord{points[1].x - size + rotation, points[1].y - rotation}
	for _, r := range points {
		if r.x < 0 || r.y < 0 || r.x >= rowSize || r.y >= gridSize {
			return false
		}
	}
	return true
}

func countTreesRotated(grid [][]rune) int {
	countTrees := 0
	for y, line := range grid {
		for x, point := range line {
			if point == '.' {
				continue
			}

			points := make([]coord, 3)
			size := 1
			for size < len(grid) {
				for rotation := 0; rotation < size; rotation++ {
					correct := calcRotatedPoints(size, rotation, x, y, len(grid), len(grid[y]), points)
					if !correct {
						continue
					}
					if grid[points[0].y][points[0].x] == '#' && grid[points[1].y][points[1].x] == '#' && grid[points[2].y][points[2].x] == '#' {
						countTrees++
					}
				}
				size++
			}
		}
	}

	return countTrees
}

func solvePart1(filename string) int {
	grid := parseFile(filename)

	start := time.Now()
	res := countTrees(grid)
	fmt.Println("Part 1 took: ", time.Since(start))
	return res
}

func solvePart2(filename string) int {
	grid := parseFile(filename)

	start := time.Now()
	res := countTreesRotated(grid)
	fmt.Println("Part 2 took: ", time.Since(start))
	return res
}

func main() {
	fmt.Println("Answer for part 1:", solvePart1("input.txt"))
	fmt.Println("Answer for part 2:", solvePart2("input.txt"))
}
