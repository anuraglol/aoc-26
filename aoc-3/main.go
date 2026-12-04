package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

type Point struct {
	r, c int
}

type Square struct {
	a, b, c, d Point
}

func inBounds(p Point, rows, cols int) bool {
	return p.r >= 0 && p.r < rows &&
		p.c >= 0 && p.c < cols
}

func main() {
	res, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer res.Close()

	var grid [][]rune

	scanner := bufio.NewScanner(res)

	for scanner.Scan() {
		line := scanner.Text()
		grid = append(grid, []rune(line))
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	rows := len(grid)
	cols := len(grid[0])

	var trees []Point

	for r, row := range grid {
		for c, ch := range row {
			if ch == '#' {
				trees = append(trees, Point{r, c})
			}
		}
	}

	seen := make(map[Square]bool)
	count := 0

	for i := 0; i < len(trees); i++ {
		for j := i + 1; j < len(trees); j++ {
			a := trees[i]
			b := trees[j]

			dr := b.r - a.r
			dc := b.c - a.c

			rotations := []Point{
				{-dc, dr},
				{dc, -dr},
			}

			for _, rot := range rotations {
				c := Point{
					r: a.r + rot.r,
					c: a.c + rot.c,
				}

				d := Point{
					r: b.r + rot.r,
					c: b.c + rot.c,
				}

				if !inBounds(c, rows, cols) ||
					!inBounds(d, rows, cols) {
					continue
				}

				if grid[c.r][c.c] != '#' ||
					grid[d.r][d.c] != '#' {
					continue
				}

				vertices := []Point{a, b, c, d}

				for x := 0; x < len(vertices); x++ {
					for y := x + 1; y < len(vertices); y++ {
						if vertices[y].r < vertices[x].r ||
							(vertices[y].r == vertices[x].r &&
								vertices[y].c < vertices[x].c) {
							vertices[x], vertices[y] = vertices[y], vertices[x]
						}
					}
				}

				sq := Square{
					a: vertices[0],
					b: vertices[1],
					c: vertices[2],
					d: vertices[3],
				}

				if !seen[sq] {
					seen[sq] = true
					count++
				}
			}
		}
	}

	fmt.Println(count)
}
