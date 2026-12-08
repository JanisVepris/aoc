package day05

import (
	"fmt"
	"regexp"
	"strings"

	"janisvepris/aoc/internal/array"
	"janisvepris/aoc/internal/conv"
	"janisvepris/aoc/internal/files"
)

type Operation int

type Btn struct {
	Operand2, Operand3 int
	Fn                 func(operand1, operand2, operand3 int) int
}

var lines []string

func Setup() {
	lines = files.ReadFile("2026/day05/input.txt")
}

func Part1() {
	result := 0

	buttons := array.Map(strings.Split(lines[0], " "), buttonFromString)

	seen := make(map[int]bool)

	for _, btn1 := range buttons {
		for _, btn2 := range buttons {
			for _, btn3 := range buttons {
				operand1 := btn1.Fn(
					0,
					btn1.Operand2,
					btn1.Operand3,
				)
				operand1 = btn2.Fn(
					operand1,
					btn2.Operand2,
					btn2.Operand3,
				)
				operand1 = btn3.Fn(
					operand1,
					btn3.Operand2,
					btn3.Operand3,
				)

				if !seen[operand1] {
					seen[operand1] = true
					result += operand1
				}
			}
		}
	}

	fmt.Printf("Part 1: %d\n", result)
}

func Part2() {
	result := 0

	buttons := array.Map(strings.Split(lines[0], " "), buttonFromString)

	seen := make([]bool, 10000)
	seen[0] = true

	stack := []int{0}

	for len(stack) > 0 {
		operand1 := array.PopInPlace(&stack)

		for _, btn := range buttons {
			res := btn.Fn(operand1, btn.Operand2, btn.Operand3)

			if res <= 9999 && !seen[res] {
				seen[res] = true
				result += res
				stack = append(stack, res)
			}
		}
	}

	fmt.Printf("Part 2: %d\n", result)
}

func buttonFromString(_ int, s string) Btn {
	btn := Btn{}
	if strings.HasPrefix(s, "[/") {
		btn.Fn = divider
		btn.Operand2 = extractOperands(s)[0]
	} else if strings.HasPrefix(s, "[*") {
		btn.Fn = multiplier
		btn.Operand2 = extractOperands(s)[0]
	} else if strings.HasPrefix(s, "[o") {
		btn.Fn = toOct
	} else if strings.Contains(s, ">") {
		operands := extractOperands(s)
		btn.Fn = replacer
		btn.Operand2, btn.Operand3 = operands[0], operands[1]
	} else if strings.HasPrefix(s, "[b") {
		btn.Fn = bkspacer
	} else {
		btn.Fn = appender
		btn.Operand2 = extractOperands(s)[0]
	}

	return btn
}

func extractOperands(s string) []int {
	regex := regexp.MustCompile(`\d+`)

	var numbers []int

	for _, match := range regex.FindAllString(s, -1) {
		numbers = append(numbers, conv.ToInt(match))
	}

	return numbers
}

func appender(operand1, operand2, _ int) int {
	if operand1 == 0 {
		return operand2
	}

	pow := 10

	for pow <= operand2 {
		pow *= 10
	}

	return operand1*pow + operand2
}

func multiplier(operand1, operand2, _ int) int {
	return operand1 * operand2
}

func divider(operand1, operand2, _ int) int {
	return operand1 / operand2
}

func replacer(operand1, operand2, operand3 int) int {
	s := strings.ReplaceAll(conv.ToStr(operand1), conv.ToStr(operand2), conv.ToStr(operand3))

	return conv.ToInt(s)
}

func bkspacer(operand1, _, _ int) int {
	return operand1 / 10
}

func toOct(operand1, _, _ int) int {
	result, place := 0, 1

	for {
		result += (operand1 % 8) * place
		place *= 10
		operand1 /= 8

		if operand1 == 0 {
			break
		}
	}

	return result
}
