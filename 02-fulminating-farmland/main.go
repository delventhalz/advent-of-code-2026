package main

import (
	"fmt"
	"os"
	"strings"
)

func waypointToPosition(waypoint rune) int {
	switch waypoint {
	case 'r':
		return 0;
	case 'o':
		return 1;
	case 'y':
		return 2;
	case 'g':
		return 3;
	case 'b':
		return 4;
	case 'v':
		return 5;
	default:
		panic(fmt.Sprintf("Unknown waypoint: %v", waypoint))
	}
}

func getDistance(start, end rune) int {
	distance := waypointToPosition(end) - waypointToPosition(start);

	if distance < 1 {
		return distance + 6
	}

	return distance
}

func partOne(input string) string {
	distance := 0
	current := 'r'

	for _, next := range input {
		distance += getDistance(current, next)
		current = next
	}

	return fmt.Sprintf("%d", distance)
}

func partTwo(input string) string {
	counts := make(map[rune]int)
	for _, waypoint := range input {
		counts[waypoint] += 1
	}

	distance := 0
	current := 'r'

	for len(counts) > 0 {
		var max_next rune
		var max_dist int

		for next := range counts {
			dist := getDistance(current, next)
			if dist > max_dist {
				max_next = next
				max_dist = dist
			}
		}

		distance += max_dist
		distance += 6 * (counts[max_next] - 1)
		current = max_next
		delete(counts, max_next)
	}

	return fmt.Sprintf("%d", distance)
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
