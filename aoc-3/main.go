package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	res, err := os.Open("input.txt")

	if err != nil {
		log.Fatalf("oops")
	}
	defer res.Close()

	var grid [][]rune

	scanner := bufio.NewScanner(res)
	if scanner.Err() != nil {
		log.Fatalf("fucked up")
	}

	for scanner.Scan() {
		line := scanner.Text()
		row := []rune{}

		for _, ch := range line {
			row = append(row, ch)
		}

		grid = append(grid, row)
	}

	count := 0

	for r, row := range grid {
		to_check := [][]int{}

		for c, ch := range row {
			if ch == '#' {
				to_check = append(to_check, []int{r, c})
			}
		}

		for i := 0; i < len(to_check); i++ {
			for j := i + 1; j < len(to_check); j++ {
				rt, ct := to_check[i][0], to_check[i][1]
				d := to_check[j][1] - ct

				if rt+d < len(grid) &&
					grid[rt+d][ct] == '#' &&
					grid[rt+d][ct+d] == '#' {
					count++
				}
			}
		}
	}

	fmt.Printf("%v\n", count)
}
