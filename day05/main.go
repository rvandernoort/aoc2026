package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	file := "day05/input.txt"
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Fprintln(os.Stderr, "usage: go run ./day05 <1|2> [file]")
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

func Trim(input string) []string {
	buttons := strings.Split(input, "]")
	trimmedButtons := []string{}
	for _, b := range buttons {
		b = strings.Trim(b, " ")
		b = strings.Replace(b, "[", "", 1)
		trimmedButtons = append(trimmedButtons, b)
	}
	return trimmedButtons[:len(trimmedButtons)-1]
}

func Atoi(str string) int {
	newNumber, err := strconv.Atoi(str)
	if err != nil {
		panic(err)
	}
	return newNumber
}

func Bksp(nmbr int) int {
	if nmbr <= 9 {
		return 0
	}
	str := strconv.Itoa(nmbr)
	str = str[:len(str)-1]
	return Atoi(str)
}

func Oct(nmbr int) int {
	str := strconv.FormatInt(int64(nmbr), 8)
	return Atoi(str)
}

func TestArrow(button string) (bool, []string) {
	l := strings.Split(button, "->")
	if len(l) == 2 {
		return true, l
	}
	return false, []string{}
}

func Rplc(nmbr int, l []string) int {
	str := strconv.Itoa(nmbr)
	newStr := []string{}
	for _, s := range str {
		if string(s) == l[0] {
			newStr = append(newStr, l[1])
		} else {
			newStr = append(newStr, string(s))
		}
	}

	return Atoi(strings.Join(newStr, ""))
}

func Mul(nmbr, sclr int) int {
	return nmbr * sclr
}

func Div(nmbr, sclr int) int {
	return nmbr / sclr
}

func App(nmbr int, value rune) int {
	if nmbr == 0 {
		return Atoi(string(value))
	}
	str := strconv.Itoa(nmbr)
	appended := strings.Join([]string{str, string(value)}, "")
	return Atoi(appended)
}

func Press(button string, currentNumber int) int {
	for _, r := range button {
		if r == 'b' {
			return Bksp(currentNumber)
		}
		if r == 'o' {
			return Oct(currentNumber)
		}
		test, l := TestArrow(button)
		if test {
			return Rplc(currentNumber, l)
		}
		if r == '*' {
			return Mul(currentNumber, Atoi(button[1:]))
		}
		if r == '/' {
			return Div(currentNumber, Atoi(button[1:]))
		}
		return App(currentNumber, r)
	}

	return -1
}

func SumNmbrs(nmbrs map[int]bool) int {
	total := 0
	for n, v := range nmbrs {
		if v {
			total += n
		}
	}
	return total
}

var nmbrs map[int]bool

func Part1(input string) int {
	buttons := Trim(input)
	nmbrs = make(map[int]bool)

	for _, b := range buttons {
		bNmbr := Press(b, 0)
		nmbrs[bNmbr] = true
		for _, b2 := range buttons {
			b2Nmbr := Press(b2, bNmbr)
			nmbrs[b2Nmbr] = true
			for _, b3 := range buttons {
				b3Nmbr := Press(b3, b2Nmbr)
				nmbrs[b3Nmbr] = true
			}
		}
	}

	return SumNmbrs(nmbrs)
}

var q []int

func Enqueue(queue []int, element int) []int {
	queue = append(queue, element)
	return queue
}

func Dequeue(queue []int) (int, []int) {
	element := queue[0]
	if len(queue) == 1 {
		var tmp = []int{}
		return element, tmp
	}
	return element, queue[1:]
}


func PressAll(buttons []string, nmbrs map[int]bool, q []int) (map[int]bool, []int) {
	n, q := Dequeue(q)
	for _, b := range buttons {
		newN := Press(b, n)
		if newN <= 9999 && !nmbrs[newN] {
			nmbrs[newN] = true
			q = Enqueue(q, newN)
		}
	}
	return nmbrs, q
}

func Part2(input string) int {
	buttons := Trim(input)
	nmbrs = make(map[int]bool)
	q = []int{}
	nmbrs[0] = true
	q = Enqueue(q, 0)

	for len(q) > 0 {
		nmbrs, q = PressAll(buttons, nmbrs, q)
	}

	return SumNmbrs(nmbrs)
}
