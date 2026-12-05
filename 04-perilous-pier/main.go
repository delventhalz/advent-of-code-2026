package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func countColors(barcode string) int {
	colorSet := make(map[rune]bool)

	for _, char := range barcode {
		if char != '?' && !colorSet[char] {
			colorSet[char] = true
		}
	}

	return len(colorSet)
}

func verifySectionPair(sectionA, sectionB string) bool {
	minLen := minInt(len(sectionA), len(sectionB))

	for i := 0; i < minLen; i += 1 {
		a := sectionA[i]
		b := sectionB[i]
		if (a != '?' && b != '?' && a != b) {
			return false
		}
	}

	return true
}

func verifySectionList(sections []string) bool {
	for _, sectionA := range sections {
		for _, sectionB := range sections {
			if sectionA != sectionB && !verifySectionPair(sectionA, sectionB) {
				return false
			}
		}
	}
	return true
}

func countInstructions(barcode string, minLen int) int {
	if minLen <= 1 {
		return 1
	}

	for l := minLen; l < len(barcode); l += 1 {
		sections := []string{}

		for i := 0; i < len(barcode); i += l {
			sections = append(sections, barcode[i:minInt(len(barcode), i+l)])
		}

		if verifySectionList(sections) {
			return l
		}
	}

	return len(barcode)
}

func partOne(input string) string {
	barcodes := strings.Split(input, "\n")
	instructionCount := 0

	for _, barcode := range barcodes {
		instructionCount += countInstructions(barcode, countColors(barcode))
	}

	return fmt.Sprintf("%v", instructionCount)
}

func partTwo(input string) string {
	barcode := strings.ReplaceAll(input, "\n", "")
	instructionCount := countInstructions(barcode, 6)
	return fmt.Sprintf("%v", instructionCount)
}

func main() {
	inputBytes, err := os.ReadFile("input.txt")

	if err != nil {
		fmt.Println("Error reading input.txt:")
		fmt.Println(err)
		os.Exit(1)
	}

	input := strings.Trim(string(inputBytes), "\n")

	start1 := time.Now()
	solve1 := partOne(input)
	time1 := time.Now().Sub(start1)
	fmt.Printf("Part One (%s): %s\n", time1, solve1)

	start2 := time.Now()
	solve2 := partTwo(input)
	time2 := time.Now().Sub(start2)
	fmt.Printf("Part Two (%s): %s\n", time2, solve2)
}
