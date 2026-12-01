package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"

	"github.com/rvandernoort/aoc2026/util"
)

func main() {
	file := "day01/input.txt"
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Fprintln(os.Stderr, "usage: go run ./day01 <1|2> [file]")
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
	m := make(map[int]int)
	lines := util.ReadLines(input)
	nums := util.ParseInts(lines)

	for _, n := range nums {
		m[n]++
	}

	keys := slices.Collect(maps.Keys(m))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(m[b], m[a])
	})

	total := 1
	for i := range 3 {
		total *= keys[i]
	}

	return total
}

func Part2(input string) int {
	m := make(map[int]int)
	lines := util.ReadLines(input)
	nums := util.ParseInts(lines)

	for _, n := range nums {
		m[n]++
	}

	keys := slices.Collect(maps.Keys(m))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(m[a], m[b])
	})

	total := 1
	for i := range 3 {
		total *= keys[i]
	}

	return total
}
