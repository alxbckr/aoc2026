# Go Cheat Sheet — AoC 2026

---

## 0. Project Structure & Commands

```
aoc2026/
├── go.mod
├── go-cheatsheet.md
├── day01/
│   ├── main.go
│   ├── main_test.go
│   └── input.txt
├── day02/
│   └── ...
```

```bash
# Init (once)
go mod init aoc2026

# Run a day
go run ./day01

# Test a day
go test ./day01

# Test a day (verbose)
go test -v ./day01

# Test all days
go test ./...

# Run a specific test by name
go test -run TestPart1 ./day01
```

---

## 1. Variables & Types

```go
// Explicit
var x int = 42
var s string = "hello"

// Inferred (inside functions only)
x := 42
s := "hello"
b := true

// Multiple assignment
a, b := 1, 2
a, b = b, a  // swap

// Constants
const Max = 1000
const (
    A = 1
    B = 2
)

// Zero values: int=0, float64=0.0, string="", bool=false, pointer=nil
```

---

## 2. Functions

```go
func add(a, b int) int {
    return a + b
}

// Multiple return values (common in Go)
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("division by zero")
    }
    return a / b, nil
}

// Ignore return value with _
result, _ := divide(10, 2)

// Variadic
func sum(nums ...int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}
sum(1, 2, 3)
sum(nums...)  // spread a slice
```

---

## 3. Lambdas / Closures

```go
// Assign to variable
double := func(x int) int { return x * 2 }
fmt.Println(double(5))

// Immediately invoked
result := func(x int) int { return x * x }(7)

// Closure captures outer variable
counter := 0
inc := func() int {
    counter++
    return counter
}
inc() // 1
inc() // 2

// Pass func as argument
func apply(nums []int, f func(int) int) []int {
    out := make([]int, len(nums))
    for i, n := range nums {
        out[i] = f(n)
    }
    return out
}
apply([]int{1, 2, 3}, func(x int) int { return x * 10 })

// Common higher-order patterns (Go has no built-ins; write them inline or as helpers)

// Sum
sum := 0
for _, n := range nums { sum += n }

// Map (transform)
doubled := make([]int, len(nums))
for i, n := range nums { doubled[i] = n * 2 }

// Filter
var evens []int
for _, n := range nums {
    if n%2 == 0 { evens = append(evens, n) }
}

// Reduce
product := 1
for _, n := range nums { product *= n }

// Any / All
any := false
for _, n := range nums { if n > 10 { any = true; break } }

all := true
for _, n := range nums { if n <= 0 { all = false; break } }

// Find (first match)
found := -1
for _, n := range nums { if n > 5 { found = n; break } }

// Count matching
count := 0
for _, n := range nums { if n%2 == 0 { count++ } }
```

---

## 4. Conditions

```go
if x > 0 {
    fmt.Println("positive")
} else if x < 0 {
    fmt.Println("negative")
} else {
    fmt.Println("zero")
}

// Init statement in if (scoped to block)
if n := compute(); n > 100 {
    fmt.Println(n)
}

// Switch (no fallthrough by default)
switch x {
case 1:
    fmt.Println("one")
case 2, 3:
    fmt.Println("two or three")
default:
    fmt.Println("other")
}

// Switch with no condition (like if/else chain)
switch {
case x < 0:
    fmt.Println("negative")
case x == 0:
    fmt.Println("zero")
default:
    fmt.Println("positive")
}
```

---

## 5. Loops

```go
// C-style for
for i := 0; i < 10; i++ {
    fmt.Println(i)
}

// While-style
for x > 0 {
    x /= 2
}

// Infinite loop
for {
    break
}

// Range over slice
nums := []int{10, 20, 30}
for i, v := range nums {
    fmt.Println(i, v)
}
for _, v := range nums { }  // ignore index
for i := range nums { }     // ignore value

// Range over map
for k, v := range myMap {
    fmt.Println(k, v)
}

// Range over string (gives runes)
for i, r := range "hello" {
    fmt.Println(i, r)  // r is rune (int32)
}

// break / continue
for i := 0; i < 10; i++ {
    if i == 5 { break }
    if i%2 == 0 { continue }
    fmt.Println(i)
}
```

---

## 6. Arrays & Slices

```go
// Array (fixed size, rarely used directly)
var arr [3]int = [3]int{1, 2, 3}

// Slice (dynamic, the go-to)
s := []int{1, 2, 3}
s = append(s, 4, 5)

// Make with length and capacity
s := make([]int, 5)       // [0 0 0 0 0]
s := make([]int, 0, 10)   // empty, cap 10

// Slicing
s[1:3]   // elements 1,2
s[:3]    // 0,1,2
s[2:]    // 2 to end

// Copy
dst := make([]int, len(src))
copy(dst, src)

// Length and capacity
len(s), cap(s)

// 2D slice
grid := make([][]int, rows)
for i := range grid {
    grid[i] = make([]int, cols)
}
grid[r][c] = 1

// Sort
import "sort"
sort.Ints(s)
sort.Strings(ss)
sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
```

---

## 7. Maps

```go
// Declare and initialize
m := map[string]int{"a": 1, "b": 2}
m := make(map[string]int)

// Read / write
m["key"] = 42
val := m["key"]

// Check existence (zero value returned if missing)
val, ok := m["key"]
if !ok {
    fmt.Println("not found")
}

// Delete
delete(m, "key")

// Iterate
for k, v := range m {
    fmt.Println(k, v)
}

// Length
len(m)

// Map of slices (common in AoC)
graph := make(map[int][]int)
graph[1] = append(graph[1], 2)
```

---

## 8. Structs

```go
// Define
type Point struct {
    X, Y int
}

// Instantiate
p := Point{X: 3, Y: 4}
p := Point{3, 4}  // positional (fragile, avoid)
var p Point       // zero value: {0, 0}

// Access fields
p.X = 10
fmt.Println(p.Y)

// Methods (value receiver)
func (p Point) Distance() float64 {
    return math.Sqrt(float64(p.X*p.X + p.Y*p.Y))
}

// Methods (pointer receiver — can mutate)
func (p *Point) Scale(factor int) {
    p.X *= factor
    p.Y *= factor
}

p.Scale(2)  // Go auto-takes address

// Anonymous struct (quick one-off)
item := struct{ Name string; Val int }{"foo", 42}

// Struct as map key
visited := map[Point]bool{}
visited[Point{1, 2}] = true
```

---

## 9. Strings & Bytes

```go
import "strings"

s := "Hello, World"

// Length (bytes, not runes)
len(s)

// Substring check
strings.Contains(s, "World")
strings.HasPrefix(s, "Hello")
strings.HasSuffix(s, "World")

// Split
parts := strings.Split("a,b,c", ",")       // ["a","b","c"]
fields := strings.Fields("  a  b  c  ")    // ["a","b","c"] (whitespace split)

// Join
strings.Join([]string{"a","b","c"}, "-")   // "a-b-c"

// Trim
strings.TrimSpace("  hi  ")                // "hi"
strings.Trim("##hi##", "#")               // "hi"
strings.TrimLeft / TrimRight

// Replace
strings.ReplaceAll(s, "l", "L")
strings.Replace(s, "l", "L", 1)  // replace first N

// Case
strings.ToUpper(s)
strings.ToLower(s)

// Index
strings.Index(s, "World")   // -1 if not found

// String <-> []byte
b := []byte(s)
s2 := string(b)

// String <-> []rune (for unicode / char indexing)
r := []rune(s)
r[0]            // first character as rune
string(r[1:3])  // substring by char index
```

---

## 10. Parsing

```go
import (
    "strconv"
    "strings"
)

// String to int
n, err := strconv.Atoi("42")
// AoC panic-on-error style:
n := mustAtoi("42")

func mustAtoi(s string) int {
    n, err := strconv.Atoi(strings.TrimSpace(s))
    if err != nil { panic(err) }
    return n
}

// Int to string
s := strconv.Itoa(42)

// String to float
f, err := strconv.ParseFloat("3.14", 64)

// Parse int with base
n, err := strconv.ParseInt("ff", 16, 64)  // hex -> 255

// Parse a line of space-separated ints (very common in AoC)
func parseInts(line string) []int {
    var out []int
    for _, f := range strings.Fields(line) {
        out = append(out, mustAtoi(f))
    }
    return out
}
// Usage: nums := parseInts("3 1 4 1 5")
```

---

## 11. Console I/O

```go
import "fmt"

// Print
fmt.Println("hello", 42)         // adds newline, spaces between args
fmt.Printf("x=%d, s=%s\n", x, s) // formatted
fmt.Print("no newline")

// Sprintf (build string)
s := fmt.Sprintf("part1=%d", answer)

// Read from stdin (useful for piped input)
var line string
fmt.Scan(&line)         // reads one word
fmt.Scanln(&a, &b)      // reads space-separated values on one line

// Read all stdin lines (AoC pipe pattern)
import (
    "bufio"
    "os"
)
scanner := bufio.NewScanner(os.Stdin)
for scanner.Scan() {
    line := scanner.Text()
    _ = line
}
```

---

## 12. File I/O

```go
import (
    "bufio"
    "os"
    "strings"
)

// Read entire file as string
data, err := os.ReadFile("input.txt")
if err != nil { panic(err) }
content := string(data)
lines := strings.Split(strings.TrimSpace(content), "\n")

// Read file line by line (memory-efficient for large files)
f, err := os.Open("input.txt")
if err != nil { panic(err) }
defer f.Close()

scanner := bufio.NewScanner(f)
for scanner.Scan() {
    line := scanner.Text()
    _ = line
}

// Write file
err = os.WriteFile("output.txt", []byte("result\n"), 0644)
if err != nil { panic(err) }

// Append to file
f, err := os.OpenFile("log.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
if err != nil { panic(err) }
defer f.Close()
fmt.Fprintln(f, "line to append")
```

---

## 13. Unit Tests

```go
// file: solution_test.go
package main

import "testing"

func TestAdd(t *testing.T) {
    got := add(2, 3)
    want := 5
    if got != want {
        t.Errorf("add(2,3) = %d, want %d", got, want)
    }
}

// Table-driven tests (idiomatic Go)
func TestAddTable(t *testing.T) {
    cases := []struct {
        a, b, want int
    }{
        {1, 2, 3},
        {0, 0, 0},
        {-1, 1, 0},
    }
    for _, c := range cases {
        got := add(c.a, c.b)
        if got != c.want {
            t.Errorf("add(%d,%d) = %d, want %d", c.a, c.b, got, c.want)
        }
    }
}

// Run tests
// $ go test ./...
// $ go test -v          (verbose)
// $ go test -run TestAdd (filter by name)
```

---

## 14. Useful Stdlib Snippets

```go
import "math"

math.Abs(-5.0)          // float64 abs
math.Max(3.0, 7.0)
math.Min(3.0, 7.0)
math.Sqrt(16.0)
math.Pow(2, 10)

// Go 1.21+ built-in min/max (works on integers too)
min(3, 7)
max(3, 7)

// Absolute value for int (no stdlib func — write your own)
func abs(x int) int {
    if x < 0 { return -x }
    return x
}

// Sort
import "sort"
sort.Ints([]int{3,1,2})
sort.Strings([]string{"c","a","b"})
sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })

// Reverse a slice
import "slices"  // Go 1.21+
slices.Reverse(s)

// Contains (Go 1.21+)
slices.Contains(s, 42)
maps.Keys(m)   // import "maps"

// Stack (use slice)
stack := []int{}
stack = append(stack, 1)          // push
top := stack[len(stack)-1]        // peek
stack = stack[:len(stack)-1]      // pop

// Queue (use slice — inefficient but fine for AoC)
queue := []int{1, 2, 3}
front := queue[0]
queue = queue[1:]

// Set (use map[T]struct{})
seen := map[int]struct{}{}
seen[42] = struct{}{}
_, ok := seen[42]  // check membership
```