package main

import "fmt"

func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func main() {
	seed := "snfmqphd"
	pstart := 1679 + 100000000000000
	plen := 16

	// seed := "abcde"
	// pstart := 60
	// plen := 8

	for i := 1; ; i++ {
		if len(seed) >= pstart+plen {
			break
		}

		cpy := seed[i-1 : i-1+i]
		seed = seed + reverseString(cpy)
	}

	fmt.Printf("the password is: %v", seed[pstart-1:pstart-1+plen])
}
