package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
)

func main() {
	res, err := os.Open("input.txt")
	seen := make(map[int]int, 2000)

	if err != nil {
		log.Fatalf("oops")
	}
	defer res.Close()

	scanner := bufio.NewScanner(res)
	for scanner.Scan() {
		line := scanner.Text()
		num, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}

		val, ok := seen[num]
		if !ok {
			seen[num] = 1
		} else {
			seen[num] = val + 1
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	sortedKeys := slices.SortedFunc(maps.Keys(seen), func(a, b int) int {
		return cmp.Compare(seen[b], seen[a])
	})

	prod := 1
	for _, k := range sortedKeys[:3] {
		prod *= seen[k]
	}

	fmt.Printf("%d\n", prod)
}
