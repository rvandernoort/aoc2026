package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"text/template"
)

var files = map[string]string{
	"main.go": `package main

import (
	"fmt"
	"os"
)

func main() {
	file := "day{{.}}/input.txt"
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Fprintln(os.Stderr, "usage: go run ./day{{.}} <1|2> [file]")
		os.Exit(1)
	}
	if len(os.Args) == 3 {
		file = os.Args[2]
	}
	b, err := os.ReadFile(file)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	switch os.Args[1] {
	case "1":
		fmt.Println(Part1(string(b)))
	case "2":
		fmt.Println(Part2(string(b)))
	default:
		fmt.Fprintln(os.Stderr, "part must be 1 or 2")
		os.Exit(1)
	}
}

func Part1(input string) int {
	return -1
}

func Part2(input string) int {
	return -1
}
`,
	"main_test.go": `package main

import (
	"os"
	"testing"
)

const (
	exampleWant1 = 0
	exampleWant2 = 0
	inputWant1   = 0
	inputWant2   = 0
)

func read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestExample(t *testing.T) {
	in := read(t, "example.txt")
	if got := Part1(in); got != exampleWant1 {
		t.Errorf("Part1 = %d, want %d", got, exampleWant1)
	}
	if got := Part2(in); got != exampleWant2 {
		t.Errorf("Part2 = %d, want %d", got, exampleWant2)
	}
}

func TestInput(t *testing.T) {
	in := read(t, "input.txt")
	if in == "" {
		t.Skip("input.txt is empty")
	}
	if got := Part1(in); got != inputWant1 {
		t.Errorf("Part1 = %d, want %d", got, inputWant1)
	}
	if got := Part2(in); got != inputWant2 {
		t.Errorf("Part2 = %d, want %d", got, inputWant2)
	}
}
`,
	"example.txt": "",
	"input.txt":   "",
}

func main() {
	if len(os.Args) != 2 {
		fail("usage: go run ./cmd/newday <day 1-25>")
	}
	n, err := strconv.Atoi(os.Args[1])
	if err != nil || n < 1 || n > 25 {
		fail("day must be a number from 1 to 25")
	}
	num := fmt.Sprintf("%02d", n)
	dir := "day" + num
	if err := os.Mkdir(dir, 0o755); err != nil {
		fail(err.Error())
	}
	for name, tmpl := range files {
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			fail(err.Error())
		}
		if err := template.Must(template.New(name).Parse(tmpl)).Execute(f, num); err != nil {
			fail(err.Error())
		}
		f.Close()
	}
	fmt.Println("created", dir, "- paste your puzzle input into", filepath.Join(dir, "input.txt"))
}

func fail(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}
