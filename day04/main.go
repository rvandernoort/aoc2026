package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/rvandernoort/aoc2026/util"
)

func main() {
	file := "day04/input.txt"
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Fprintln(os.Stderr, "usage: go run ./day04 <1|2> [file]")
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

var colors = []string{"r", "o", "y", "g", "b", "v"}

func AddOptions(options, instr []string) []string {
	if instr[len(instr)-1] == "?" {
		for _, c := range colors {
			newInstr := append(instr[:len(instr)-1], c)
			options = append(options, strings.Join(newInstr, ""))
		}
	} else {
		options = append(options, strings.Join(instr, ""))
	}

	return options
}

func CheckColor(code, option string) bool {
	if code == "?" {
		return false
	}
	if code != option {
		return true
	}
	return false
}

func CheckCorrectness(code, option []string) bool {
	for i := range code {
		if CheckColor(code[i], option[i%len(option)]) {
			return false
		}
	}

	return true
}

func Part1(input string) int {
	barcodes := util.ReadLines(input)
	instructions := 0

	for _, b := range barcodes {
		code := strings.Split(b, "")
		options := AddOptions([]string{}, []string{code[0]})

		for len(options) > 0 {
			option := strings.Split(options[0], "")
			options = options[1:]

			correct := CheckCorrectness(code, option)

			if correct {
				instructions += len(option)
				break
			} else {
				newOption := append(option, code[len(option)])
				options = AddOptions(options, newOption)
			}
		}
	}

	return instructions
}

func CheckColor2(code, option string) bool {
	if code == "?" || option == "?" {
		return false
	}
	if code != option {
		return true
	}
	return false
}

func CheckCorrectness2(code, option []string) bool {
	for i := range code {
		if CheckColor2(code[i], option[i%len(option)]) {
			return false
		}
	}

	return true
}

func Part2(input string) int {
	barcode := strings.Join(util.ReadLines(input), "")
	code := strings.Split(barcode, "")
	options := []string{code[0]}

	for len(options) > 0 {
		option := strings.Split(options[0], "")
		options = options[1:]

		correct := CheckCorrectness2(code, option)

		if correct {
			return len(option)
		} else {
			newOption := append(option, code[len(option)])
			options = append(options, strings.Join(newOption, ""))
		}
	}

	return -1
}
