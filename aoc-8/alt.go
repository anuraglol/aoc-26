package main

import "fmt"

func lengthAt(n, seedLen int64) int64 {
	return seedLen + n*(n+1)/2
}

func charAt(seed string, idx int64) byte {
	seedLen := int64(len(seed))

	// Find the first step whose string contains idx.
	lo, hi := int64(0), int64(1)

	for lengthAt(hi, seedLen) <= idx {
		hi *= 2
	}

	for lo < hi {
		mid := lo + (hi-lo)/2

		if lengthAt(mid, seedLen) > idx {
			hi = mid
		} else {
			lo = mid + 1
		}
	}

	n := lo

	for n > 0 {
		prevLen := lengthAt(n-1, seedLen)

		if idx >= prevLen {
			// Character belongs to the reversed appended portion.
			idx = 2*n - 2 - (idx - prevLen)
			n--
			continue
		}

		// Character is unchanged across multiple steps.
		// Jump directly to the earliest relevant step.
		lo, hi := int64(0), n-1

		for lo < hi {
			mid := lo + (hi-lo)/2

			if lengthAt(mid, seedLen) > idx {
				hi = mid
			} else {
				lo = mid + 1
			}
		}

		n = lo
	}

	return seed[idx]
}

func main() {
	seed := "snfmqphd"
	pstart := int64(1679) + 100000000000000
	plen := 16

	password := make([]byte, plen)

	for i := 0; i < plen; i++ {
		password[i] = charAt(seed, pstart-1+int64(i))
	}

	fmt.Printf("the password is: %s\n", password)
}
