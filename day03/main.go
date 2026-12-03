package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/rvandernoort/aoc2026/util"
)

func main() {
	file := "day03/input.txt"
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Fprintln(os.Stderr, "usage: go run ./day03 <1|2> [file]")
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

type Tree struct {
	X, Y int
}

func Part1(input string) int {
	rows := util.ReadLines(input)
	trees := make(map[Tree]int)
	width := len(rows[0])

	for i, r := range rows {
		cols := strings.Split(r, "")
		for j, c := range cols {
			if c == "#" {
				trees[Tree{i, j}] = 1
			}
		}
	}

	keys := slices.Collect(maps.Keys(trees))
	squares := 0
	for _, t := range keys {
		for j := 1; j < width-t.X; j++ {
			if trees[Tree{t.X + j, t.Y}] == 1 && trees[Tree{t.X, t.Y + j}] == 1 && trees[Tree{t.X + j, t.Y + j}] == 1 {
				squares++
			}
		}
	}

	return squares
}

func Part2(input string) int {
	rows := util.ReadLines(input)
	trees := make(map[Tree]int)
	length := len(rows)
	width := len(rows[0])

	for i, r := range rows {
		cols := strings.Split(r, "")
		for j, c := range cols {
			if c == "#" {
				trees[Tree{j, i}] = 1
			}
		}
	}

	keys := slices.Collect(maps.Keys(trees))
	squares := 0
	for _, t := range keys {
		for i := 0; i < length-t.Y; i++ {
			for j := 1; j < width-t.X; j++ {
				if trees[Tree{t.X + j, t.Y + i}] == 1 && trees[Tree{t.X - i, t.Y + j}] == 1 && trees[Tree{t.X + j - i, t.Y + j + i}] == 1 {
					squares++
				}
			}
		}
	}

	return squares
}
