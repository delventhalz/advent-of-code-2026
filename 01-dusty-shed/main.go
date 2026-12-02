package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type LineCount struct {
	Line string
	Count int
}

func countLines(input string) []LineCount {
	lines := strings.Split(input, "\n")
	counts := make(map[string]int)

	for _, line := range lines {
		counts[line] += 1
	}

	var pairs []LineCount
	for line, count := range counts {
		pairs = append(pairs, LineCount{line, count})
	}

	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].Count > pairs[j].Count
	})

	return pairs
}

func partOne(input string) string {
	lineCounts := countLines(input)
	product := 1

	for _, lineCount := range lineCounts[0:3] {
		id, _ := strconv.Atoi(lineCount.Line)
		product *= id
	}

	return fmt.Sprintf("%d", product)
}

func partTwo(input string) string {
	lineCounts := countLines(input)
	product := 1

	for _, lineCount := range lineCounts[len(lineCounts)-3:] {
		id, _ := strconv.Atoi(lineCount.Line)
		product *= id
	}

	return fmt.Sprintf("%d", product)
}

func main() {
	inputBytes, err := os.ReadFile("input.txt")

	if err != nil {
		fmt.Println("Error reading input.txt:")
		fmt.Println(err)
		os.Exit(1)
	}

	input := strings.Trim(string(inputBytes), "\n")
	fmt.Printf("Part One Solution: %s\n", partOne(input))
	fmt.Printf("Part Two Solution: %s\n", partTwo(input))
}
