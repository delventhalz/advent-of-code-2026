package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

type FromInstruction struct {
	id string
	target string
	x int
	y int
}

type BetweenInstruction struct {
	id string
	a string
	b string
}

func parseAtLine(atLine string) (string, [2]int) {
	parts := strings.Split(atLine, " is at ")
	intStrs := strings.Split(parts[1], ",")
	x, _ := strconv.Atoi(intStrs[0])
	y, _ := strconv.Atoi(intStrs[1])
	return parts[0], [2]int{x, y}
}

func parseFromLine(fromLine string) FromInstruction {
	parts := strings.Split(fromLine, " is ")
	suffixParts := strings.Split(parts[1], " from ")
	intStrs := strings.Split(suffixParts[0], ",")
	x, _ := strconv.Atoi(intStrs[0])
	y, _ := strconv.Atoi(intStrs[1])
	return FromInstruction{parts[0], suffixParts[1], x, y}
}

func parseBetweenLine(betweenLine string) BetweenInstruction {
	parts := strings.Split(betweenLine, " is between ")
	suffixParts := strings.Split(parts[1], " and ")
	return BetweenInstruction{parts[0], suffixParts[0], suffixParts[1]}
}

func parseAllCoordinates(input string) map[string][2]int {
	lines := strings.Split(input, "\n")
	coordinates := make(map[string][2]int)

	froms := []FromInstruction{}
	betweens := []BetweenInstruction{}

	for _, line := range lines {
		switch {
		case strings.Contains(line, " is at "):
			id, coords := parseAtLine(line)
			coordinates[id] = coords
		case strings.Contains(line, " from "):
			froms = append(froms, parseFromLine(line))
		case strings.Contains(line, " is between "):
			betweens = append(betweens, parseBetweenLine(line))
		default:
			panic(fmt.Sprintf("Unparsable line: %s", line))
		}
	}

	preUpdateLength := 0

	for preUpdateLength != len(coordinates) {
		preUpdateLength = len(coordinates)
		fromRemoves := []int{}
		betweenRemoves := []int{}

		for i, from := range froms {
			if coords, ok := coordinates[from.target]; ok {
				coordinates[from.id] = [2]int{
					coords[0] + from.x,
					coords[1] + from.y,
				}
				fromRemoves = append(fromRemoves, i)
			}
		}

		for i, between := range betweens {
			if coordsA, okA := coordinates[between.a]; okA {
				if coordsB, okB := coordinates[between.b]; okB {
					coordinates[between.id] = [2]int{
						(coordsA[0] + coordsB[0]) / 2,
						(coordsA[1] + coordsB[1]) / 2,
					}
					betweenRemoves = append(betweenRemoves, i)
				}
			}
		}

		slices.SortFunc(fromRemoves, func(a, b int) int {
			return b - a
		})
		for _, i := range fromRemoves {
			froms[i] = froms[len(froms) - 1]
			froms = froms[:len(froms) - 1]
		}

		slices.SortFunc(betweenRemoves, func(a, b int) int {
			return b - a
		})
		for _, i := range betweenRemoves {
			betweens[i] = betweens[len(betweens) - 1]
			betweens = betweens[:len(betweens) - 1]
		}
	}

	return coordinates
}

func partOne(input string) string {
	coordinates := parseAllCoordinates(input)
	return fmt.Sprintf("%v", coordinates["SHOVEL"])
}

func partTwo(input string) string {
	return ""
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
