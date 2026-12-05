package main

import (
	"fmt"
	"os"
	"strings"
)

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func countSquaresFrom(rows []string, x int, y int) int {
	row := rows[y]
	count := 0

	if (row[x] != '#') {
		return count
	}

	maxDeltaY := len(rows) - y
	maxDeltaX := len(row) - x
	maxX := x + minInt(maxDeltaY, maxDeltaX)
	minX := minInt(x + 1, maxX)

	for gap, cell := range row[minX:maxX] {
		if (cell == '#') {
			delta := gap + 1
			candidate := rows[y + delta]
			if candidate[x] == '#' && candidate[x + delta] == '#' {
				count += 1
			}
		}
	}

	return count
}

func isTreeAt(rows []string, x int, y int) bool {
	return y >= 0 &&
		y < len(rows) &&
		x >= 0 &&
		x < len(rows[y]) &&
		rows[y][x] == '#'
}

func countRotatedSquaresFrom(rows []string, x int, y int) int {
	if (rows[y][x] != '#') {
		return 0
	}

	count := 0


	for nextY := y; nextY < len(rows); nextY += 1 {
		for nextX := x; nextX < len(rows[y]); nextX += 1 {
			if (nextX == x && nextY == y) {
				continue
			}

			if (rows[nextY][nextX] == '#') {
				deltaX := nextX - x
				deltaY := nextY - y
				hasThirdPoint := isTreeAt(rows, nextX - deltaY, nextY + deltaX)
				hasFourthPoint := isTreeAt(rows, x - deltaY, y + deltaX)
				if (hasThirdPoint && hasFourthPoint) {
					count += 1
				}
			}

		}
	}

	return count
}

func partOne(input string) string {
	rows := strings.Split(input, "\n")
	count := 0

	for y, row := range rows[:len(rows)-1] {
		for x, _ := range row {
			count += countSquaresFrom(rows, x, y)
		}
	}

	return fmt.Sprintf("%d", count)
}

func partTwo(input string) string {
	rows := strings.Split(input, "\n")
	count := 0

	for y, row := range rows[:len(rows)-1] {
		for x, _ := range row {
			count += countRotatedSquaresFrom(rows, x, y)

			// Looks like countRotatedSquares double-counts non-rotated squares
			// ...there are two ways of fixing this
			count -= countSquaresFrom(rows, x, y)
		}
	}

	return fmt.Sprintf("%d", count)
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
