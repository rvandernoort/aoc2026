package util

import (
	"strconv"
	"strings"
)

func ReadLines(input string) []string {
	return strings.Split(strings.TrimSpace(input), "\n")
}

func ParseInts(lines []string) []int {
	var nums []int
	for _, l := range lines {
		n, err := strconv.Atoi(l)
		if err != nil {
			panic(err)
		}
		nums = append(nums, n)
	}
	return nums
}
