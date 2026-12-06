package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
)

func parseConnectionMap(input string) map[string][]string {
	lines := strings.Split(input, "\n")
	connections := make(map[string][]string)

	for _, line := range lines {
		parts := strings.Split(line, "-")
		id := parts[0]
		connectedIds := strings.Split(parts[1], ",")
		connections[id] = connectedIds
	}

	for id, connectedIds := range connections {
		for _, connectedId := range connectedIds {
			if !slices.Contains(connections[connectedId], id) {
				connections[connectedId] = append(connections[connectedId], id)
			}
		}
	}

	return connections
}

func findStartEnd(connections map[string][]string) (string, string) {
	idsByCount := make(map[int][]string)
	countsById := make(map[string]int)

	for id, connectedIds := range connections {
		idsByCount[len(connectedIds)] = append(idsByCount[len(connectedIds)], id)
		countsById[id] = len(connectedIds)
	}

	if len(idsByCount[0]) > 0 {
		panic(fmt.Sprintf("Found lights with no connections: %d", len(idsByCount[0])))
	}
	if len(idsByCount[1]) > 0 {
		panic(fmt.Sprintf("Found lights with one connection: %d", len(idsByCount[1])))
	}
	if len(idsByCount[2]) != 4 {
		panic(fmt.Sprintf("Did not find four corners: %d", len(idsByCount[2])))
	}
	if len(idsByCount[3]) % 4 != 0 {
		panic(fmt.Sprintf("Did not find four even edges: %d", len(idsByCount[3])))
	}

	width := len(idsByCount[3]) / 4 + 2
	if width % 2 != 1 {
		panic(fmt.Sprintf("Did not find a width with an exact middle: %d", width))
	}

	var start, end string
	traversed := make(map[string]bool)
	distance := 0
	locId := idsByCount[2][0] // (0, 0)

	// Find first edge space, i.e. (1, 0)
	for _, connectedId := range connections[locId] {
		if countsById[connectedId] == 3 {
			traversed[locId] = true
			distance += 1
			locId = connectedId
			break
		}
	}

	if distance == 0 {
		panic(fmt.Sprintf("Found no edge connected to corner: %s", locId))
	}

	// Walk first edge, i.e. (1...X, 0)
	for countsById[locId] == 3 {
		if distance == width / 2 {
			start = locId
		}

		for _, connectedId := range connections[locId] {
			if !traversed[connectedId] && countsById[connectedId] < 4 {
				traversed[locId] = true
				distance += 1
				locId = connectedId
				break
			}
		}
	}

	// Find first space on second edge, i.e. (X, 1)
	// (Don't care about distance)
	for _, connectedId := range connections[locId] {
		if !traversed[connectedId] && countsById[connectedId] == 3 {
			traversed[locId] = true
			locId = connectedId
			break
		}
	}

	// Walk second edge, i.e. (X, 1...Y)
	for countsById[locId] == 3 {
		for _, connectedId := range connections[locId] {
			if !traversed[connectedId] && countsById[connectedId] < 4 {
				traversed[locId] = true
				locId = connectedId
				break
			}
		}
	}

	distance = 0

	// Find first space on third edge, i.e. (X-1, Y)
	for _, connectedId := range connections[locId] {
		if !traversed[connectedId] && countsById[connectedId] == 3 {
			traversed[locId] = true
			distance += 1
			locId = connectedId
			break
		}
	}

	// Walk third edge to middle
	for countsById[locId] == 3 {
		if distance == width / 2 {
			end = locId
			break
		}

		for _, connectedId := range connections[locId] {
			if !traversed[connectedId] && countsById[connectedId] < 4 {
				traversed[locId] = true
				distance += 1
				locId = connectedId
				break
			}
		}
	}

	return start, end
}

func findPath(connections map[string][]string, start string, end string) []string {
	visited := make(map[string]bool)
	distances := make(map[string]int)
	unvisitedDistances := make(map[string]int)

	distances[start] = 1
	unvisitedDistances[start] = 1
	var next string

	for next != end && len(unvisitedDistances) > 0 {
		nextDist := 0

		for id, dist := range unvisitedDistances {
			if !visited[id] && (nextDist == 0 || dist < nextDist) {
				next = id
				nextDist = dist
			}
		}

		for _, connectedId := range connections[next] {
			if distances[connectedId] == 0 || distances[connectedId] > nextDist {
				distances[connectedId] = nextDist + 1
				unvisitedDistances[connectedId] = nextDist + 1
			}
		}

		visited[next] = true
		delete(unvisitedDistances, next)
	}

	if distances[end] == 0 {
		panic(fmt.Sprintf("Failed to find path to end: %s", end))
	}

	path := []string{end}
	next = end

	for next != start {
		nextDist := 0

		for _, connectedId := range connections[next] {
			if distances[connectedId] > 0 && (nextDist == 0 || distances[connectedId] < nextDist) {
				next = connectedId
				nextDist = distances[connectedId]
			}
		}

		path = append(path, next)
	}

	for i := 0; i < len(path) / 2; i += 1 {
		temp := path[i]
		path[i] = path[len(path) - 1 - i]
		path[len(path) - 1 - i] = temp
	}

	return path
}

func partOne(input string) string {
	connections := parseConnectionMap(input)
	start, end := findStartEnd(connections)
	path := findPath(connections, start, end)
	return path[len(path) / 2]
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
