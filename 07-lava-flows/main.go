package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Operation struct {
	key string
	id string
	a string
	b string
	x int
	y int
}

func parseAt(atLine string) Operation {
	parts := strings.Split(atLine, " is at ")
	intStrs := strings.Split(parts[1], ",")
	x, _ := strconv.Atoi(intStrs[0])
	y, _ := strconv.Atoi(intStrs[1])

	return Operation{
		key: "at",
		id: parts[0],
		x: x,
		y: y,
	}
}

func parseFrom(fromLine string) Operation {
	parts := strings.Split(fromLine, " is ")
	suffixParts := strings.Split(parts[1], " from ")
	intStrs := strings.Split(suffixParts[0], ",")
	x, _ := strconv.Atoi(intStrs[0])
	y, _ := strconv.Atoi(intStrs[1])

	return Operation{
		key: "from",
		id: parts[0],
		a: suffixParts[1],
		x: x,
		y: y,
	}
}

func parseBetween(betweenLine string) Operation {
	parts := strings.Split(betweenLine, " is between ")
	suffixParts := strings.Split(parts[1], " and ")

	return Operation{
		key: "between",
		id: parts[0],
		a: suffixParts[0],
		b: suffixParts[1],
	}
}

func invertFrom(fromOp Operation) Operation {
	return Operation{
		key: "from",
		id: fromOp.a,
		a: fromOp.id,
		x: -fromOp.x,
		y: -fromOp.y,
	}
}

func invertBetween(betweenOp Operation) (Operation, Operation) {
	beyondA := Operation{
		key: "beyond",
		id: betweenOp.a,
		a: betweenOp.id,
		b: betweenOp.b,
	}
	beyondB := Operation{
		key: "beyond",
		id: betweenOp.b,
		a: betweenOp.id,
		b: betweenOp.a,
	}
	return beyondA, beyondB
}

func toOpSortVal(op Operation) int {
	switch (op.key) {
	case "at":
		return 1
	case "from":
		return 2
	case "between":
		return 3
	case "beyond":
		return 4
	default:
		panic(fmt.Sprintf("Unexpected op key: %s", op.key))
	}
}

func parseOperations(input string) map[string][]Operation {
	operations := make(map[string][]Operation)
	lines := strings.Split(input, "\n")

	for _, line := range lines {
		switch {
		case strings.Contains(line, " is at "):
			op := parseAt(line)
			operations[op.id] = append(operations[op.id], op)

		case strings.Contains(line, " from "):
			op := parseFrom(line)
			operations[op.id] = append(operations[op.id], op)
			operations[op.a] = append(operations[op.a], invertFrom(op))

		case strings.Contains(line, " is between "):
			op := parseBetween(line)
			operations[op.id] = append(operations[op.id], op)
			beyondA, beyondB := invertBetween(op)
			operations[op.a] = append(operations[op.a], beyondA)
			operations[op.b] = append(operations[op.b], beyondB)

		default:
			panic(fmt.Sprintf("Unparsable line: %s", line))
		}
	}

	for _, ops := range operations {
		slices.SortFunc(ops, func(a, b Operation) int {
			return toOpSortVal(a) - toOpSortVal(b)
		})
	}

	return operations
}

func solveOp(coordinates map[string][2]int, op Operation) (bool, [2]int, []string) {
	nowhere := [2]int{-1, -1}
	nothing := []string{}

	// No point in running the operation if we already have the coordinates
	if _, ok := coordinates[op.id]; ok {
		return false, nowhere, nothing
	}

	if op.key == "at" {
		return true, [2]int{op.x, op.y}, nothing
	}

	coordsA, okA := coordinates[op.a]
	if op.key == "from" {
		switch {
		case !okA:
			return false, nowhere, []string{op.a}
		default:
			coords := [2]int{
				coordsA[0] + op.x,
				coordsA[1] + op.y,
			}
			return true, coords, nothing
		}
	}

	coordsB, okB := coordinates[op.b]
	switch {
	case !okA && !okB:
		return false, nowhere, []string{op.a, op.b}
	case !okA:
		return false, nowhere, []string{op.a}
	case !okB:
		return false, nowhere, []string{op.b}
	default:
		switch op.key {
		case "between":
			coords := [2]int{
				(coordsA[0] + coordsB[0]) / 2,
				(coordsA[1] + coordsB[1]) / 2,
			}
			return true, coords, nothing
		case "beyond":
			coords := [2]int{
				coordsA[0] - (coordsB[0] - coordsA[0]),
				coordsA[1] - (coordsB[1] - coordsA[1]),
			}
			return true, coords, nothing
		}
	}

	return false, nowhere, nothing
}

func findCoordinatesOf(input string, targetId string) [2]int {
	operations := parseOperations(input)
	coordinates := make(map[string][2]int)
	lastCoordsLength := -1

	for lastCoordsLength != len(coordinates) && len(operations) > 0 {
		lastCoordsLength = len(coordinates)

		if coords, ok := coordinates[targetId]; ok {
			return coords;
		}

		for id, ops := range operations {
			for _, op := range ops {
				if ok, coords, _ := solveOp(coordinates, op); ok {
					coordinates[id] = coords
					delete(operations, id)
					break
				}
			}
		}
	}

	if coords, ok := coordinates[targetId]; ok {
		return coords;
	}

	return [2]int{-1, -1}
}

func partOne(input string) string {
	return fmt.Sprintf("%v", findCoordinatesOf(input, "SHOVEL"))
}

func partTwo(input string) string {
	return fmt.Sprintf("%v", findCoordinatesOf(input, "X"))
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
