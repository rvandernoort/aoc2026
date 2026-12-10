package main

import (
	"os"
	"testing"
)

const (
	exampleWant1 = 4268
	exampleWant2 = 35332647
	inputWant1   = 24972
	inputWant2   = 38828852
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

func TestBksp(t *testing.T) {
	if Bksp(0) != 0 {
		t.Errorf("0 not 0")
	}
	if Bksp(9) != 0 {
		t.Errorf("9 not 0")
	}
	if Bksp(26) != 2 {
		t.Errorf("26 not 2")
	}
	next := Bksp(26)
	if Bksp(next) != 0 {
		t.Errorf("Double press fail")
	}
}

func TestOc(t *testing.T) {
	if Oct(123) != 173 {
		t.Errorf("123 not 173")
	}
	next := Oct(123)
	if Oct(next) != 255 {
		t.Errorf("Double press fail")
	}
}

func TestTestArrow(t *testing.T) {
	test, l := TestArrow("1->8")
	if !test {
		t.Errorf("Failed test")
	}
	if l[0] != "1" && l[1] != "8" {
		t.Errorf("Failed list")
	}
}

func TestReplc(t *testing.T) {
	if Rplc(101, []string{"1", "8"}) != 808 {
		t.Errorf("101 not 808")
	}
	if Rplc(0, []string{"0", "8"}) != 8 {
		t.Errorf("0 not 8")
	}
}

func TestMul(t * testing.T) {
	if Mul(0, 11) != 0 {
		t.Errorf("0, 11 not 0")
	}
	if Mul(123, 11) != 1353 {
		t.Errorf("123, 11 not 1353")
	}
}

func TestDiv(t * testing.T) {
	if Div(118, 7) != 16 {
		t.Errorf("118, 7 not 16")
	}
	next := Div(118, 7)
	if Div(next, 7) != 2 {
		t.Errorf("Double press fail")
	}
}

func TestApp(t *testing.T) {
	if App(0, '3') != 3 {
		t.Errorf("0 not 3")
	}
	next := App(0, '3')
	if App(next, '3') != 33 {
		t.Errorf("Double press fail")
	}
}
