package day03

import (
	"fmt"

	"janisvepris/aoc/internal/files"
	"janisvepris/aoc/internal/geom"
)

var (
	grid          []string
	height, width = 0, 0
)

func Setup() {
	grid = files.ReadFile("2026/day03/input.txt")
}

func Part1() {
	result := 0

	height, width = len(grid), len(grid[0])

	treesInRow := make([]int, 0, width)

	for y, row := range grid {
		treesInRow = treesInRow[:0]

		for x := 0; x < width; x++ {
			if row[x] == '#' {
				treesInRow = append(treesInRow, x)
			}
		}

		for i, x1 := range treesInRow {
			for _, x2 := range treesInRow[i+1:] {
				squareSize := x2 - x1

				if y+squareSize > height-1 {
					break
				}

				if grid[y+squareSize][x1] == '#' && grid[y+squareSize][x2] == '#' {
					result++
				}
			}
		}
	}

	fmt.Printf("Part 1: %d\n", result)
}

func Part2() {
	result := 0

	height, width = len(grid), len(grid[0])

	var trees []geom.Point2D

	for y, row := range grid {
		for x := 0; x < width; x++ {
			if row[x] == '#' {
				trees = append(trees, geom.Point2D{X: x, Y: y})
			}
		}
	}

	isTree := func(p geom.Point2D) bool {
		return p.X >= 0 && p.X < width && p.Y >= 0 && p.Y < height && grid[p.Y][p.X] == '#'
	}

	for i, tree1 := range trees {
		for _, tree2 := range trees[i+1:] {
			t1t2 := geom.Vec2DFromPoints(tree1, tree2)

			if t1t2.Y > tree1.X {
				break
			}

			if t1t2.X <= 0 {
				// only consider trees to the right of tree1 to avoid duplicates
				continue
			}

			turned := t1t2.Rotate90CW()
			t1t3 := t1t2.Add(turned)

			tree3 := geom.Vec2D(tree1).Add(t1t3).ToPoint2D()

			if !isTree(tree3) {
				continue
			}

			tree4 := geom.Vec2D(tree1).Add(turned).ToPoint2D()

			if isTree(tree4) {
				result++
			}
		}
	}

	fmt.Printf("Part 2: %d\n", result)
}
