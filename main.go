//go:generate go run tools/generate_registry.go

package main

import (
	"flag"
	"fmt"
	"slices"
	"time"

	"janisvepris/aoc/internal/crap"
	"janisvepris/aoc/internal/str"
)

func main() {
	var year string
	var day string
	var downloadInput bool
	var createTemplate bool
	var listSolutions bool

	flag.StringVar(&year, "y", "", "Year of the challenge")
	flag.StringVar(&day, "d", "00", "Day of the challenge")
	flag.BoolVar(&downloadInput, "dl", false, "Download input data for the specified day and year")
	flag.BoolVar(&createTemplate, "t", false, "Create template solution.go for the specified day and year")
	flag.BoolVar(&listSolutions, "l", false, "List all available solutions.")
	flag.Parse()

	if listSolutions {
		ListSolutions()
		return
	}

	if year == "" {
		fmt.Println("Year must be specified.")
		flag.Usage()
		return
	}

	day = str.PadLeft(day, 2, "0")


	if day != "00" && createTemplate {
		GenerateSolution(year, day)
	}

	if day != "00" && downloadInput {
		DownloadInput(year, day)
	}

	if createTemplate || downloadInput || listSolutions {
		return
	}

	yearSolutions, foundYear := solutions[year]
	if !foundYear {
		fmt.Printf("No solutions found for year %s\n", year)
		fmt.Println("Available years:")
		if len(solutions) == 0 {
			fmt.Println("  (none - run 'go generate' to build registry)")
		} else {
			for y := range solutions {
				fmt.Printf("  %s\n", y)
			}
		}
		return
	}

	if day == "00" {
		keys := make([]string, 0, len(yearSolutions))
		for key := range yearSolutions {
			keys = append(keys, key)
		}
		slices.Sort(keys)

		now := time.Now()
		for _, key := range keys {
			fmt.Printf("\n=== %s-%s ===\n", year, key)
			solution := yearSolutions[key]
			solution()
		}
		fmt.Printf("\n====== Yeah %s done ======\n", year)
		crap.PrintDuration(time.Since(now))

		return
	}

	solution, foundDay := yearSolutions[day]
	if !foundDay {
		fmt.Printf("No solution found for year %s, day %s\n", year, day)
		fmt.Printf("Available days for %s:\n", year)
		for d := range yearSolutions {
			fmt.Printf("  %s\n", d)
		}
		return
	}

	solution()
}
