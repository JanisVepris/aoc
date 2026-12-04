package day04

import (
	"fmt"
	"math/bits"
	"strings"

	"janisvepris/aoc/internal/files"
)

var lines []string

func Setup() {
	lines = files.ReadFile("2026/day04/input.txt")
}

func Part1() {
	result := 0

	for _, line := range lines {
		uniqueCharacters := countUniqueCharacters(line)

		var matches [8]byte

		for k := uniqueCharacters; k <= len(line); k++ {
			matches = [8]byte{}
			ok := true

			for i := 0; i < len(line); i++ {
				char := line[i]

				if char == '?' {
					continue
				}

				instruction := i % k

				if matches[instruction] == 0 {
					matches[instruction] = char
				} else if matches[instruction] != char {
					ok = false
					break
				}
			}

			if ok {
				result += k
				break
			}
		}
	}

	fmt.Printf("Part 1: %d\n", result)
}

func Part2() {
	result := 0

	line := strings.Join(lines, "")
	length := len(line)

	matches := make([]byte, length)

	uniqueCharacters := countUniqueCharacters(line)

	for k := uniqueCharacters; k <= len(line); k++ {
		copy(matches, line[:k])
		ok := true

		for i := k; i < len(line); i++ {
			char := line[i]

			if char == '?' {
				continue
			}

			instruction := i % k

			if matches[instruction] == '?' {
				matches[instruction] = char
			} else if matches[instruction] != char {
				ok = false
				break
			}
		}

		if ok {
			result += k
			break
		}
	}

	fmt.Printf("Part 2: %d\n", result)
}

func countUniqueCharacters(line string) int {
	var seen uint32

	for i := 0; i < len(line); i++ {
		if line[i] == '?' {
			continue
		}

		seen |= 1 << (line[i] - 'a')
	}

	return max(1, bits.OnesCount32(seen))
}
