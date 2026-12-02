package main

import (
	"os"
	"testing"
)

const (
	exampleWant1 = 16
	exampleWant2 = 32
	inputWant1   = 3790
	inputWant2   = 6409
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
	in = read(t, "example-2.txt")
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
