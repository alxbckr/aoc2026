package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

type GraphList struct {
	adjList map[int][]int
}

type Coord struct {
	x, y int
}

func NewGraphList() *GraphList {
	return &GraphList{
		adjList: make(map[int][]int),
	}
}

func (g *GraphList) AddVertex(vertex int) {
	if _, exists := g.adjList[vertex]; !exists {
		g.adjList[vertex] = []int{}
	}
}

func (g *GraphList) AddEdge(from, to int) {
	g.AddVertex(from)
	g.AddVertex(to)
	g.adjList[from] = append(g.adjList[from], to)
	g.adjList[to] = append(g.adjList[to], from)
}

func (g *GraphList) Print() {
	for v, n := range g.adjList {
		fmt.Printf("%v -> %v\n", v, n)
	}
}

func parseFile(filename string) []string {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	content := string(data)
	return strings.Split(content, "\n")
}

func initGraph(input []string) *GraphList {
	g := NewGraphList()

	for _, s := range input {
		parts := strings.Split(s, "-")
		parts2 := strings.Split(parts[1], ",")
		for _, p := range parts2 {
			a, _ := strconv.Atoi(parts[0])
			b, _ := strconv.Atoi(p)
			g.AddEdge(a, b)
		}
	}

	return g
}

func bfs(g *GraphList, start int) map[int]int {
	visited := make(map[int]bool)
	queue := []int{start}
	dist := make(map[int]int)
	dist[start] = 0

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if visited[current] {
			continue
		}

		visited[current] = true

		for _, neighbour := range g.adjList[current] {
			if !visited[neighbour] {
				dist[neighbour] = dist[current] + 1
				queue = append(queue, neighbour)
			}
		}
	}
	return dist
}

func shortestDist(g *GraphList, start int, end int) int {
	visited := make(map[int]bool)
	queue := []int{start}
	dist := make(map[int]int)
	dist[start] = 0

	for len(queue) > 0 {
		current := queue[0]
		if current == end {
			break
		}
		queue = queue[1:]
		if visited[current] {
			continue
		}

		visited[current] = true

		for _, neighbour := range g.adjList[current] {
			if !visited[neighbour] {
				dist[neighbour] = dist[current] + 1
				queue = append(queue, neighbour)
			}
		}
	}
	return dist[end]
}

func shortestPath(g *GraphList, start int, end int) []int {
	visited := make(map[int]bool)
	queue := []int{start}
	parent := make(map[int]int)

	for len(queue) > 0 {
		current := queue[0]
		if current == end {
			break
		}
		queue = queue[1:]
		if visited[current] {
			continue
		}

		visited[current] = true

		for _, neighbour := range g.adjList[current] {
			if !visited[neighbour] {
				parent[neighbour] = current
				queue = append(queue, neighbour)
			}
		}
	}

	path := []int{}
	for node := end; ; node = parent[node] {
		path = append(path, node)
		if node == start {
			break
		}
	}

	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}

func getCoord(start int, edgeX []int, edgeY []int, g *GraphList) Coord {
	// shortest dist to edgeX is coord
	x := len(edgeX)
	y := len(edgeY)
	for _, e := range edgeX {
		d := shortestDist(g, start, e)
		x = min(d, x)
	}
	for _, e := range edgeY {
		d := shortestDist(g, start, e)
		y = min(d, y)
	}
	return Coord{x: x, y: y}
}

func buildCoords(start int, g *GraphList) [][]int {

	coords := make(map[int]Coord)
	posToNode := make(map[Coord]int)

	place := func(node, x, y int) {
		coords[node] = Coord{x: x, y: y}
		posToNode[Coord{x: x, y: y}] = node
	}

	place(start, 0, 0)
	place(g.adjList[start][0], 0, 1)
	place(g.adjList[start][1], 1, 0)

	visited := map[int]bool{start: true, g.adjList[start][0]: true, g.adjList[start][1]: true}
	queue := []int{start, g.adjList[start][0], g.adjList[start][1]}

	maxX := 2
	maxY := 2

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		c := coords[current]
		x, y := c.x, c.y

		for _, neighbour := range g.adjList[current] {
			if visited[neighbour] {
				continue
			}

			visited[neighbour] = true

			for _, pos := range []Coord{{x: x - 1, y: y}, {x: x + 1, y: y}, {x: x, y: y - 1}, {x: x, y: y + 1}} {
				if pos.x < 0 || pos.y < 0 || pos.x > 2 || pos.y > 2 {
					continue
				}
				if _, taken := posToNode[pos]; !taken {
					place(neighbour, pos.x, pos.y)
					break
				}
			}

			queue = append(queue, neighbour)
		}
	}

	matrix := make([][]int, maxX+1)
	for i := range matrix {
		matrix[i] = make([]int, maxY+1)
	}
	for node, pos := range coords {
		matrix[pos.y][pos.y] = node
	}
	return matrix
}

func solvePart1(filename string) int {
	ans := 0

	lines := parseFile(filename)
	g := initGraph(lines)

	start := time.Now()

	dist := make([]map[int]int, 0)
	for k, v := range g.adjList {
		if len(v) == 2 {
			dist = append(dist, bfs(g, k))
		}
	}

	for k, v := range g.adjList {
		if len(v) == 4 && dist[0][k] == dist[1][k] && dist[0][k] == dist[2][k] && dist[0][k] == dist[3][k] {
			ans = k
		}
	}

	fmt.Println("Part 1 took: ", time.Since(start))
	return ans
}

func solvePart2(filename string) int {
	ans := 0

	lines := parseFile(filename)
	g := initGraph(lines)

	start := time.Now()

	corners := make([]int, 0)
	cornersDist := make([]int, 4)

	for k, v := range g.adjList {
		if len(v) == 2 {
			corners = append(corners, k)
			fmt.Printf("Vertex = %v\n", k)
		}
	}

	// coords := buildCoords(minId, g)
	// fmt.Println(coords)

	// our 0,0
	slices.Sort(corners)

	for i := 1; i < 4; i++ {
		cornersDist[i] = shortestDist(g, corners[0], corners[i])
	}

	xIdx := 0
	yIdx := 0
	gridSize := slices.Min(cornersDist[1:])
	for i := 1; i < 4; i++ {
		if cornersDist[i] == gridSize && xIdx == 0 {
			xIdx = i
		} else if cornersDist[i] == gridSize && yIdx == 0 {
			yIdx = i
		}
	}

	edgeX := shortestPath(g, corners[0], corners[xIdx])
	edgeY := shortestPath(g, corners[0], corners[yIdx])

	fmt.Println(edgeX)
	fmt.Println(edgeY)

	p1Old := getCoord(1, edgeX, edgeY, g)
	fmt.Printf("Old P1: %v:\n", p1Old)
	fmt.Printf("Old P2: %v:\n", getCoord(2, edgeX, edgeY, g))
	fmt.Printf("Old P3: %v:\n", getCoord(3, edgeX, edgeY, g))

	fmt.Printf("Size: %v:\n", gridSize)

	p1New := Coord{x: p1Old.x, y: gridSize - 1 - p1Old.y}
	fmt.Printf("New P1: %v:\n", p1New)
	offset := Coord{x: 47 - p1New.x, y: 30 - p1New.y}
	fmt.Printf("Offset: %v:\n", offset)

	resOld := getCoord(2026, edgeX, edgeY, g)
	fmt.Printf("2602 old: %v", resOld)
	res := Coord{x: resOld.x + offset.x, y: gridSize - 1 - resOld.y + offset.y}
	fmt.Printf("2602 new: %v", res)
	fmt.Println("Part 2 took: ", time.Since(start))
	return ans
}

func main() {
	fmt.Println("Answer for part 1:", solvePart1("input.txt"))
	fmt.Println("Answer for part 2:", solvePart2("input.txt"))
}
