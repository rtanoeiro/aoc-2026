package day03

import (
	"aoc-2026/aoc_errors"
	"aoc-2026/reader"
	"errors"
	"log/slog"
	"math"
)

type Position struct {
	X int
	Y int
}

type Trees struct {
	firstTree  Position
	secondTree Position
	thirdTree  Position
	fourthTree Position
}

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
	slog.Debug("grid dimensions", "width", gridWidth, "height", gridHeight)

	maxGridScan := int(math.Min(float64(gridHeight), float64(gridWidth)))
	squares := 0
	rotatedSquares := 0
	// i represents rows, and j represents columns
	// when dealing with rotated squares, since we'll be dealing with
	// vectors, they will be named x, and y like coordinates in a 2d axis
	for i := 0; i < gridHeight; i++ {
		for j := 0; j < gridWidth; j++ {
			squares += checkCorners(i, j, maxGridScan, input, false)
			rotatedSquares += checkCorners(i, j, maxGridScan, input, true)
		}
	}

	return reader.Int64ToStr(int64(squares)), reader.Int64ToStr(int64(rotatedSquares)), nil
}

// checkCorners checks all cornes in the matrix
// "i" is the current row, and "j" is the current column
func checkCorners(i, j, maxGridSize int, input []string, rotation bool) int {
	slog.Debug("checking location", "i", i, "j", j, "Max grid size", maxGridSize)

	// in case we don't have a tree, no point in checking anything!
	if input[i][j:j+1] != "#" {
		return 0
	}

	squares := 0
	for grid := 1; grid < maxGridSize; grid++ {
		if i+grid >= len(input[0]) {
			continue
		}

		if j+grid >= len(input) {
			continue
		}

		if getCharAtLocation(input[i], j) == "#" && getCharAtLocation(input[i], j+grid) == "#" && getCharAtLocation(input[i+grid], j) == "#" && getCharAtLocation(input[i+grid], j+grid) == "#" {
			slog.Debug("found tree", "i", i, "j", j, "grid size", grid)
			squares++
		}
	}

	// outside of grid loop as this doesn't need a variable grid size
	if rotation {
		rotatedSquaresInPos, trees := checkRotatedSquares(i, j, input)
		squares += rotatedSquaresInPos

		for index, tree := range trees {
			slog.Debug("/n")
			slog.Debug("Positions of tree", "Tree number", index)
			slog.Debug("Tree N1", "X", tree.firstTree.X, "Y", tree.firstTree.Y)
			slog.Debug("Tree N2", "X", tree.secondTree.X, "Y", tree.secondTree.Y)
			slog.Debug("Tree N3", "X", tree.thirdTree.X, "Y", tree.thirdTree.Y)
			slog.Debug("Tree N4", "X", tree.fourthTree.X, "Y", tree.fourthTree.Y)
			slog.Debug("/n")
		}
	}

	return squares
}

func getCharAtLocation(text string, location int) string {
	if location > len(text) {
		return ""
	}

	return text[location : location+1]
}

func checkRotatedSquares(i, j int, input []string) (int, []Trees) {
	rotatedTrees := 0
	trees := []Trees{}
	gridWidth := len(input[0])
	gridHeight := len(input)

	// From the current position we loop through all the tree that is to the right of it
	// Once we find a tree to the right, we create a vector. If we place that vector there now
	// and rotate 90 degrees and find another tree, then we continue, place the new vector there,
	// rotate 90 degrees again, and if if finds a tree, then we have a rotated square!
	//
	// if i and j, are already at the limit, we can't also find anything

	for x := 0; x < gridHeight; x++ {
		for y := 0; y < gridWidth; y++ {

			// We skip the current location we are
			if x <= i || y <= j {
				continue
			}
			// if the current position is to the left of the current one
			// or at the same column as the current column, it's impossible
			// to draw a square, so we skip it
			if y <= j {
				continue
			}

			// If we find a tree that's to the right of the first tree
			// that entered this function we just need to look if the vector
			// after rotating 90 degrees gets to another tree
			if getCharAtLocation(input[x], y) == "#" { // find second tree
				//slog.Debug("Found second tree", "x", x, "y", y)
				thirdTreeX, thirdTreeY := rotate(i, j, x, y, -1*math.Pi)

				// If after rotating the second tree, we get to a position outside the board
				// We just skip it
				if !isInsideBoard(thirdTreeX, thirdTreeY, gridHeight, gridWidth) {
					//slog.Debug("Third Tree Coordinates canditates is outside the board")
					continue
				}

				// If we find the third tree, the key to find the fourth tree is to just
				// add the vector from the first to second on top of the third
				if getCharAtLocation(input[thirdTreeX], thirdTreeY) == "#" { //find third tree
					//slog.Debug("Found third tree", "x", thirdTreeX, "y", thirdTreeY)
					// This calculates the vector from the first tree (entered this func)
					// to the second tree (entered the previous if)
					firstVectorX := x - i
					firstVectorY := y - j

					// If the current if is true, then we have the third tree
					// by adding the vector from before, we finalise the square
					// if there's a tree there, then we have a rotated tree
					fourthX := thirdTreeX + firstVectorX
					fourthY := thirdTreeY + firstVectorY

					// If after adding the vector to the third three, we get to a position outside the board
					// We just skip it
					if !isInsideBoard(fourthX, fourthY, gridHeight, gridWidth) {
						//slog.Debug("Fourth Tree Coordinates canditates is outside the board")
						continue
					}

					if getCharAtLocation(input[fourthX], fourthY) == "#" {
						//slog.Debug("Found fourth tree", "x", fourthX, "y", fourthY)
						rotatedPositions := Trees{
							firstTree:  Position{X: i, Y: j},
							secondTree: Position{X: x, Y: y},
							thirdTree:  Position{X: thirdTreeX, Y: thirdTreeY},
							fourthTree: Position{X: fourthX, Y: fourthY},
						}
						trees = append(trees, rotatedPositions)
						rotatedTrees++
					}
				}
			}

		}
	}

	return rotatedTrees, trees
}

func isInsideBoard(x int, y int, gridHeight int, gridWidth int) bool {
	if (x >= 0 && x < gridHeight) && (y >= 0 && y < gridWidth) {
		return true
	}
	return false
}

// formula to rotate a vector is:
// x2 = x1 * cos(theta) - y1*sin(theta)
// y2 = x1 * sin(theta) + y1*cos(theta)
// in our case, x1, and y1 are going to be the next tree found
func rotate(x1, y1, x2, y2 int, degrees float64) (int, int) {
	// since we have two points (the two trees)
	// we calculate a vector from one to the other
	vectorX := x2 - x1
	vectorY := y2 - y1
	slog.Debug("Vector from one point to another", "vectorX", vectorX, "vectorY", vectorY)

	// now with the vector from one tree to another, we rotate it
	x3 := vectorX*int(math.Cos(degrees/2)) - vectorY*int(math.Sin(degrees/2))
	y3 := vectorX*int(math.Sin(degrees/2)) + vectorY*int(math.Cos(degrees/2))

	slog.Debug("Position of vector after rotating", "i", x3+x1, "j", y3+y1)

	return x3 + x1, y3 + y1

}
