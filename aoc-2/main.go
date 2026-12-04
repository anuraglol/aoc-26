package main

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
)

func is_valid(c rune) bool {
	return c == 'r' || c == 'o' || c == 'y' || c == 'g' || c == 'b' || c == 'v'
}

func main() {
	res, err := os.Open("input.txt")
	current := 'r'
	steps := 0

	score := map[rune]int{
		'r': 1,
		'o': 2,
		'y': 3,
		'g': 4, 'b': 5, 'v': 6,
	}

	if err != nil {
		log.Fatalf("oops")
	}
	defer res.Close()

	reader := bufio.NewReader(res)

	inputs := []rune{}

	for {
		r, _, err := reader.ReadRune()
		if err != nil {
			if err == io.EOF {
				break
			}
			log.Fatal(err)
		}
		if !is_valid(r) {
			break
		} else {
			inputs = append(inputs, r)
		}
	}

	for len(inputs) > 0 {
		slices.SortFunc(inputs, func(a, b rune) int {
			da := (score[a] - score[current] + 6) % 6
			db := (score[b] - score[current] + 6) % 6

			if da == 0 {
				da = 6
			}
			if db == 0 {
				db = 6
			}

			return cmp.Compare(db, da)
		})

		r := inputs[0]

		dist := (score[r] - score[current] + 6) % 6
		if dist == 0 {
			dist = 6
		}

		steps += dist
		current = r

		inputs = inputs[1:]
	}

	for _, r := range inputs {
		if !is_valid(r) {
			break
		} else {
			if r == current {
				steps += 6
			} else {
				if score[r] > score[current] {
					steps += score[r] - score[current]
				} else {
					steps += 6 - (score[current] - score[r])
				}
			}
		}
		current = r
	}

	fmt.Println("score: %d", steps)
}
