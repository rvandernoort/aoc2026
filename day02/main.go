package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {
	file := "day02/input.txt"
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Fprintln(os.Stderr, "usage: go run ./day02 <1|2> [file]")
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

func MakeMap() map[string]int {
	m := make(map[string]int)
	m["r"] = 1
	m["o"] = 2
	m["y"] = 3
	m["g"] = 4
	m["b"] = 5
	m["v"] = 6

	return m
}

func Part1(input string) int {
	m := MakeMap()

	input = strings.ReplaceAll(input, "\n", "")
	instr := strings.Split(input, "")
	dist := 0
	pos := "r"

	for _, i := range instr {
		diff := m[i] - m[pos]
		if diff == 0 {
			dist += 6
		} else if diff < 0 {
			dist += 6 + diff
		} else {
			dist += diff
		}

		pos = i
	}

	return dist
}

func Part2(input string) int {
	m := MakeMap()

	input = strings.ReplaceAll(input, "\n", "")
	instr := strings.Split(input, "")

	dist := func(s string) int {
		diff := m[s] - m["r"]
		d := 0
		if diff == 0 {
			d = 6
		} else if diff < 0 {
			d = 6 + diff
		} else {
			d = diff
		}
		return d
	}

	slices.SortFunc(instr, func(a, b string) int {
		return cmp.Compare(dist(b), dist(a))
	})

	return Part1(strings.Join(instr, ""))
}
