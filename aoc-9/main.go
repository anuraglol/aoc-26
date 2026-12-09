package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func connects(tile, direction string) bool {
	switch tile {
	case "|":
		return direction == "top" || direction == "bottom"
	case "-":
		return direction == "left" || direction == "right"
	case "F":
		return direction == "bottom" || direction == "right"
	case "7":
		return direction == "bottom" || direction == "left"
	case "L":
		return direction == "top" || direction == "right"
	case "J":
		return direction == "top" || direction == "left"
	}
	return false
}

func caseMapper(t, b, l, r bool) string {
	switch {
	case l && r:
		return "-"
	case t && b:
		return "|"
	case b && r:
		return "F"
	case b && l:
		return "7"
	case t && r:
		return "L"
	case t && l:
		return "J"
	}
	return ""
}

func possible(tile, direction string) bool {
	switch tile {
	case "#":
		return false
	case ".":
		return true
	default:
		return connects(tile, direction)
	}
}

func infer(matrix [][]string, i, j int, rows, cols int) string {
	var top, bottom, left, right bool
	var topPossible, bottomPossible, leftPossible, rightPossible bool

	if i > 0 {
		top = connects(matrix[i-1][j], "bottom")
		topPossible = possible(matrix[i-1][j], "bottom")
	}

	if i < rows-1 {
		bottom = connects(matrix[i+1][j], "top")
		bottomPossible = possible(matrix[i+1][j], "top")
	}

	if j > 0 {
		left = connects(matrix[i][j-1], "right")
		leftPossible = possible(matrix[i][j-1], "right")
	}

	if j < cols-1 {
		right = connects(matrix[i][j+1], "left")
		rightPossible = possible(matrix[i][j+1], "left")
	}

	directions := []struct {
		name     string
		required bool
		possible bool
	}{
		{"top", top, topPossible},
		{"bottom", bottom, bottomPossible},
		{"left", left, leftPossible},
		{"right", right, rightPossible},
	}

	var requiredCount, possibleCount int
	var t, b, l, r bool

	for _, d := range directions {
		if d.required {
			requiredCount++
		}
		if d.possible {
			possibleCount++
		}
	}

	if requiredCount > 2 || possibleCount < 2 {
		return ""
	}

	if requiredCount == 2 {
		t, b, l, r = top, bottom, left, right
		return caseMapper(t, b, l, r)
	}

	if possibleCount == 2 {
		return caseMapper(topPossible, bottomPossible, leftPossible, rightPossible)
	}

	return ""
}

func calcTime(matrix [][]string) int {
	time := 0

	for i := range matrix {
		for j := range matrix[i] {
			pf := 1 + i + 1000*j
			time += timeMapper(matrix[i][j]) * pf
		}
	}

	return time
}

func timeMapper(ch string) int {
	switch ch {
	case "|":
		return 2
	case "-":
		return 3
	case "F":
		return 5
	case "7":
		return 7
	case "L":
		return 11
	case "J":
		return 13
	}
	return 0
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var matrix [][]string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		matrix = append(matrix, strings.Split(line, ""))
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	if len(matrix) == 0 {
		log.Fatal("empty input")
	}

	rows := len(matrix)
	cols := len(matrix[0])

	for _, row := range matrix {
		if len(row) != cols {
			log.Fatal("inconsistent row lengths")
		}
	}

	for {
		changed := false

		for i := 0; i < rows; i++ {
			for j := 0; j < cols; j++ {
				if matrix[i][j] != "." {
					continue
				}

				mapped := infer(matrix, i, j, rows, cols)

				if mapped != "" {
					matrix[i][j] = mapped
					changed = true
				}
			}
		}

		if !changed {
			break
		}
	}

	fmt.Printf("time taken: %d\n", calcTime(matrix))
}
