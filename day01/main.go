package day01

import (
	"aoc-2026/aoc_errors"
	"aoc-2026/reader"
	"log/slog"
	"slices"
)

func Solution(day string) (string, string, error) {
	input, errInput := reader.Read(day)
	if errInput != nil {
		return aoc_errors.ReadError, aoc_errors.ReadError, errInput
	}
	occurrenceMap := createMapWithOccurrences(input)
	mostCommon := findThreeMostCommon(occurrenceMap)
	leastCommon := findThreeLeastCommon(occurrenceMap)
	firstAns := multiplyMostCommon(mostCommon)
	secondAns := multiplyMostCommon(leastCommon)

	return reader.Int64ToStr(firstAns), reader.Int64ToStr(secondAns), nil
}

// Count how many times each ID appears in the input.
func createMapWithOccurrences(input []string) map[string]int64 {
	occurrences := map[string]int64{}
	for _, val := range input {
		_, ok := occurrences[val]
		if !ok {
			occurrences[val] = 1
			continue
		}

		occurrences[val] += 1
	}
	return occurrences
}

// Compare occurrence counts to choose three IDs for part one.
func findThreeMostCommon(idMap map[string]int64) []string {
	mostCommon := make([]string, 3)
	i := 0
	for val, occurences := range idMap {
		// fill in the first 3 values of the list
		if i < 3 {
			mostCommon[0] = val
			i++
			slices.Sort(mostCommon)
			continue
		}

		// replace the first stored ID that appears less often than this one.
		for index, item := range mostCommon {
			if occurences > idMap[item] {
				mostCommon[index] = val
				break
			}

		}
	}
	slog.Info("Most common values", "most common", mostCommon)
	return mostCommon
}

// For part two, look for IDs with smaller counts.
func findThreeLeastCommon(idMap map[string]int64) []string {
	mostCommon := make([]string, 3)
	i := 0
	for val, occurences := range idMap {
		// fill in the first 3 values of the list
		if i < 3 {
			mostCommon[0] = val
			i++
			slices.Sort(mostCommon)
			continue
		}

		// replace the first stored ID that appears more often than this one.
		for index, item := range mostCommon {
			if occurences < idMap[item] {
				mostCommon[index] = val
				break
			}

		}
	}
	slog.Info("Least common values", "most common", mostCommon)
	return mostCommon
}

func multiplyMostCommon(common []string) int64 {
	sum := int64(1)
	for index := range common {
		sum = sum * reader.StrToInt64(common[index])
	}
	return sum
}
