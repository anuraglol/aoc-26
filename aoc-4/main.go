package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func minInstructions(barcode string) int {
	n := len(barcode)

	for k := 1; k <= n; k++ {
		pattern := make([]byte, k)
		valid := true

		for i := range n {
			c := barcode[i]

			if c == '?' {
				continue
			}

			idx := i % k

			if pattern[idx] == 0 {
				pattern[idx] = c
			} else if pattern[idx] != c {
				valid = false
				break
			}
		}

		if valid {
			return k
		}
	}

	return n
}

func main() {
	res, err := os.Open("input.txt")

	if err != nil {
		log.Fatalf("oops")
	}
	defer res.Close()
	total := 0

	var builder strings.Builder

	scanner := bufio.NewScanner(res)
	for scanner.Scan() {
		builder.WriteString(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	result := builder.String()
	total += minInstructions(result)

	fmt.Println(total)
}
