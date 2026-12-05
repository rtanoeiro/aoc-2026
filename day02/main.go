package day02

import (
	"aoc-2026/aoc_errors"
	"aoc-2026/reader"
	"log/slog"
	"strings"
)

const waypoints = "roygbv"

var FirstMapOrder map[string]int = map[string]int{
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

var SecondMapOrder []string = []string{"r", "v", "b", "g", "y", "o"}

func Solution(day string) (string, string, error) {
	input, errInput := reader.Read(day)
	if errInput != nil {
		return aoc_errors.ReadError, aoc_errors.ReadError, errInput
	}
	finalInput := input[0]
	firstAns := firstStep(finalInput)
	secondAns := secondStep(finalInput)

	return reader.Int64ToStr(firstAns), reader.Int64ToStr(secondAns), nil
}

// find the total distance travelled based on waypoints
func firstStep(input string) int64 {
	distance := int64(0)
	previousInstruction := "r"
	for _, instruction := range input {
		// When the previous instruction is the same as the current one
		// the robot goes through all to find the same position again
		if string(instruction) == previousInstruction {
			distance += 6
			previousInstruction = string(instruction)
			continue
		}

		prevIndex := FirstMapOrder[previousInstruction]
		nextIndex := FirstMapOrder[string(instruction)]
		distToTravel := int64(nextIndex - prevIndex)

		// if robot travels from "o" to "r", distToTravel = -1
		// which means it
		if distToTravel < 0 {
			distToTravel = int64(6) + distToTravel
		}
		distance += distToTravel
		previousInstruction = string(instruction)
	}

	return distance
}

// rearrange order to maximize distance travelled. The idea here is that based
// on a starting point what order of instructions would make the robot walk more
// start from "r" we need to rearrange all "r" in sequence, then "o", followed by
// "y", and so on... After it's rearranged, calculate new distance travelled
func secondStep(input string) int64 {
	rearrangedProgram := "r"

	// SecondMapOrder holds the order on which we maximize going from a instruction
	// into the next
	for _, instructOrder := range SecondMapOrder {
		slog.Info("Checking instructions", "instruction", instructOrder)

		// in case a instruction doesn't exist in list of instructions, skip it
		if !strings.Contains(input, string(instructOrder)) {
			slog.Info("Instruction not found, skipping it", "instruction", instructOrder)
			continue
		}

		firstInstructIndex := strings.Index(input, instructOrder)
		slog.Info("First index found at", "index", firstInstructIndex)
		rearrangedProgram = rearrangeInstruct(input[firstInstructIndex:], rearrangedProgram, instructOrder)
	}

	slog.Info("Rearranged order", "order", rearrangedProgram)
	return firstStep(rearrangedProgram)
}

// Recursive function that iterates over the instructions
func rearrangeInstruct(input, rearrangedInput, instruction string) string {
	slog.Info("Checking input", "input", input)

	// base case. imagine looking for "r" and there "rrr" at the end
	// this will recursivelly call itself until the last "r" is there
	// adding an "r" via "rearrangedInput+instruction" at L108 for every
	// time it calls itself
	if len(input) == 1 {
		return rearrangedInput
	}

	nextIndex := strings.Index(input, instruction)
	// second base case. In case we don't have any other of that instruction
	// return what was accumulated so far.
	if nextIndex == -1 {
		return rearrangedInput
	}

	// call itself again, this time with the updated rearrangedInput including
	// last found instruction, and a shorter input, so we keep looking into
	// a smaller set
	rearrangedInput = rearrangeInstruct(input[nextIndex+1:], rearrangedInput+instruction, instruction)

	return rearrangedInput
}
