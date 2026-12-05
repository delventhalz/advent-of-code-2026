package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func unsafeAtoi(val string) int {
	asInt, _ := strconv.Atoi(val)
	return asInt
}

func toOctal(display int) int {
	octal := strconv.FormatInt(int64(display), 8)
	return unsafeAtoi(octal)
}

func backspace(displayStr string) int {
	if (len(displayStr) <= 1) {
		return 0
	}

	truncated := displayStr[0:len(displayStr) - 1]
	return unsafeAtoi(truncated)
}

func replace(displayStr string, target string, replacement string) int {
	replaced := strings.ReplaceAll(displayStr, target, replacement)
	return unsafeAtoi(replaced)
}

func affix(displayStr string, postfix string) int {
	if (displayStr == "0") {
		return unsafeAtoi(postfix)
	}

	affixed := displayStr + postfix
	return unsafeAtoi(affixed)
}

func pressButton(display int, button string) int {
	displayStr := strconv.Itoa(display)

	switch button {
	case "[oct]":
		return toOctal(display)
	case "[bksp]":
		return backspace(displayStr)
	}

	replacer := strings.NewReplacer("[", "", "]", "", "*", "", "/", "")
	cleaned := replacer.Replace(button)

	if strings.Contains(button, "->") {
		operands := strings.Split(cleaned, "->")
		return replace(displayStr, operands[0], operands[1])
	}

	switch {
	case strings.Contains(button, "*"):
		return display * unsafeAtoi(cleaned)
	case strings.Contains(button, "/"):
		return display / unsafeAtoi(cleaned)
	default:
		return affix(displayStr, cleaned)
	}
}

func clampedPressButton(display int, button string) int {
	result := pressButton(display, button)
	if result > 9999 {
		return display
	}
	return result
}

func partOne(input string) string {
	buttons := strings.Split(input, " ")
	resultSet := make(map[int]bool)

	for _, first := range buttons {
		firstResult := pressButton(0, first)
		resultSet[firstResult] = true

		for _, second := range buttons {
			secondResult := pressButton(firstResult, second)
			resultSet[secondResult] = true

			for _, third := range buttons {
				thirdResult := pressButton(secondResult, third)
				resultSet[thirdResult] = true
			}
		}
	}

	sum := 0
	for result := range resultSet {
		sum += result
	}

	return fmt.Sprintf("%d", sum)
}

func partTwo(input string) string {
	buttons := strings.Split(input, " ")
	resultSet := make(map[int]bool)
	resultSet[0] = true
	toCheck := []int{0}

	for len(toCheck) > 0 {
		display := toCheck[0]
		toCheck = toCheck[1:]

		for _, button := range buttons {
			result := clampedPressButton(display, button)
			if !resultSet[result] {
				resultSet[result] = true
				toCheck = append(toCheck, result)
			}
		}
	}

	sum := 0
	for result := range resultSet {
		sum += result
	}

	return fmt.Sprintf("%d", sum)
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
