package day02

import (
	"fmt"

	"janisvepris/aoc/internal/files"
)

var lines []string

func Setup() {
	lines = files.ReadFile("2026/day02/input.txt")
}

var positions = [256]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func distance(from, to int) int {
	return (to-from+5)%6 + 1
}

func Part1() {
	sequence := lines[0]
	result := 0
	on := 0

	for i := 0; i < len(sequence); i++ {
		to := positions[sequence[i]]

		if on == to {
			result += 6
			continue
		}

		result += distance(on, to)
		on = to
	}

	fmt.Printf("Part 1: %d\n", result)
}

func Part2() {
	sequence := lines[0]

	var counts [256]int

	for i := 0; i < len(sequence); i++ {
		counts[sequence[i]]++
	}

	result, on := 0, 0

	for _, point := range []byte("rvbgyo") {
		count := counts[point]

		if count == 0 {
			continue
		}

		to := positions[point]

		result += distance(on, to) + 6*(count-1)

		on = to
	}

	fmt.Printf("Part 2: %d\n", result)
}
