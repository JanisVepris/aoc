package day01

import (
	"fmt"
	"math"

	"janisvepris/aoc/internal/conv"
	"janisvepris/aoc/internal/files"
)

var lines []string

func Setup() {
	lines = files.ReadFile("2026/day01/input.txt")
}

func Part1() {
	counts := make([]int, 1000)

	for _, line := range lines {
		number := conv.StrToInt(line)
		counts[number]++
	}

	var max [3]int

	for number, count := range counts {
		switch {
		case count > counts[max[0]]:
			max[0], max[1], max[2] = number, max[0], max[1]
		case count > counts[max[1]]:
			max[1], max[2] = number, max[1]
		case count > counts[max[2]]:
			max[2] = number
		}
	}

	result := max[0] * max[1] * max[2]

	fmt.Printf("Part 1: %d\n", result)
}

func Part2() {
	counts := make([]int, 1001)

	for _, line := range lines {
		number := conv.StrToInt(line)
		counts[number]++
	}

	counts[1000] = math.MaxInt

	var min [3]int
	min[0], min[1], min[2] = 1000, 1000, 1000

	for number, count := range counts {
		if count == 0 {
			continue
		}

		switch {
		case count < counts[min[0]]:
			min[0], min[1], min[2] = number, min[0], min[1]
		case count < counts[min[1]]:
			min[1], min[2] = number, min[1]
		case count < counts[min[2]]:
			min[2] = number
		}
	}

	result := min[0] * min[1] * min[2]
	fmt.Printf("Part 2: %d\n", result)
}
