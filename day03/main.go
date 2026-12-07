package day03

import (
	"aoc-2026/aoc_errors"
	"aoc-2026/reader"
	"errors"
	"log/slog"
	"math"
)

// For day 03 we need to evaluate how many groups of trees we have in a square
// of a grid. This will need a sliding window across the grid.
// Starting with size 1 (one node to the other), and up to the grid size

func Solution(day string) (string, string, error) {
	input, errInput := reader.Read(day)
	if errInput != nil {
		return aoc_errors.ReadError, aoc_errors.ReadError, errInput
	}
	squares, rotatedSquares, _ := slideGrid(input)
	return squares, rotatedSquares, nil
}

// This function will slide trough the grid
func slideGrid(input []string) (string, string, error) {
	if len(input) == 0 {
		return "0", "0", errors.New("failed to slide into grid, no input")
	}

	gridWidth := len(input[0])
	gridHeight := len(input)
	slog.Info("grid dimensions", "width", gridWidth, "height", gridHeight)

	maxGridScan := int(math.Min(float64(gridHeight), float64(gridWidth)))
	// the grid can't grow bigger than the minimun size
	// in this loop, we'll scan the grid in various sizes
	// and find locations where each corner has a tree
	// i represent rows, and j represents columns
	squares := 0
	rotatedSquares := 0
	for grid := 1; grid <= maxGridScan; grid++ {
		for i := 0; i < gridHeight; i++ {
			for j := 0; j < gridWidth; j++ {

				if checkCorners(i, j, grid, input) {
					squares++
					rotatedSquares++
				}

				// the check on the rotated grid needs to check rotations
				// of the gridzie up to its size
				rotatedSquares += checkCornersV2(i, j, grid, input)
			}
		}
	}

	return reader.Int64ToStr(int64(squares)), reader.Int64ToStr(int64(rotatedSquares)), nil
}

// checkCorners checks all cornes in the matrix
// "i" is the current row, and "j" is the current column
func checkCorners(i, j, gridSize int, input []string) bool {
	//slog.Info("checking location", "i", i, "j", j, "grid size", gridSize)

	if i+gridSize >= len(input[0]) {
		return false
	}

	if j+gridSize >= len(input) {
		return false
	}

	if getCharAtLocation(input[i], j) == "#" && getCharAtLocation(input[i], j+gridSize) == "#" && getCharAtLocation(input[i+gridSize], j) == "#" && getCharAtLocation(input[i+gridSize], j+gridSize) == "#" {
		slog.Info("found tree", "i", i, "j", j, "grid size", gridSize)
		return true
	}

	return false
}

func getCharAtLocation(text string, location int) string {
	if location > len(text) {
		return ""
	}

	return text[location : location+1]
}

// checkCorners checks all cornes in the matrix, even for rotated squares
// "i" is the current row, and "j" is the current column
// the pattern for rotated squares is, the position shift of "j" in a line "i"
// startint at 0, needs to match the position line shift of the tree
// i.e in a grid that is 5x5, a tree starting at 0,1, needs to have the next tree
// at 1,5, instead of 0,5
func checkCornersV2(i, j, gridSize int, input []string) int {
	rotatedTrees := 0
	// Position i,j is an anchor, we rotate from there
	slog.Info("checking location", "i", i, "j", j, "grid size", gridSize)

	for gridRotation := 0; gridRotation < gridSize; gridRotation++ {
		slog.Info("checking rotation", "rotation", gridRotation)
		if i+gridRotation > len(input) || i+gridSize-gridRotation > len(input) {
			if gridSize == 4 {
				slog.Info("skipped section based on i")
			}
			continue
		}

		if j-gridRotation < 0 || j+gridSize-gridRotation < 0 || j+gridSize-gridRotation > len(input) {
			if gridSize == 4 {
				slog.Info("skipped section based on j")
			}
			continue
		}

		// first and third tree "walk" in j
		firstTree := getCharAtLocation(input[i], j) == "#"
		thirdTree := getCharAtLocation(input[i+gridSize], j+gridSize-gridRotation) == "#"

		// second and fourth tree "walk" in i
		secondTree := getCharAtLocation(input[i+gridRotation], j) == "#"
		fourthTree := getCharAtLocation(input[i+gridSize-gridRotation], j) == "#"

		if firstTree && secondTree && thirdTree && fourthTree {
			rotatedTrees++
		}
	}

	return rotatedTrees
}
