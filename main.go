package main

import (
	"aoc-2026/aoc_errors"
	"aoc-2026/day02"
	"fmt"
	"log/slog"
	"os"
)

var day = "day02"

func main() {
	firstAns, secondAns, errAns := day02.Solution(day)
	if errAns != nil {
		slog.Error("Failed to find a solution", "error", errAns)
		os.Exit(1)
	}
	slog.Info("Solutions", "First Step", fmt.Sprintf(aoc_errors.BaseSolution, firstAns), "Second Step", fmt.Sprintf(aoc_errors.BaseSolution, secondAns))

}
