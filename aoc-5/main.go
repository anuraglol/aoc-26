package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"
)

func map_ixn(ixn string, curr int) int {
	val := ixn[1 : len(ixn)-1]
	op1 := val[0]

	if len(val) == 1 {
		s := strconv.Itoa(curr) + val
		result, err := strconv.Atoi(s)
		if err != nil {
			log.Fatalf("oops")
		}

		return result
	} else if op1 == '*' || op1 == '/' {
		n, e := strconv.Atoi(val[1:])
		if e != nil {
			log.Fatalf("oops")
		}

		if op1 == '*' {
			return n * curr
		} else {
			return curr / n
		}
	} else if strings.Contains(val, "->") {
		ixns := strings.Split(val, "->")
		a, b := ixns[0], ixns[1]

		iter := strings.Split(strconv.Itoa(curr), "")
		res := iter
		for i, c := range iter {
			if c == a {
				res[i] = b
			}
		}

		n, e := strconv.Atoi(strings.Join(res, ""))
		if e != nil {
			log.Fatalf("oops")
		}

		return n
	} else if val == "oct" {
		oct, _ := strconv.Atoi(strconv.FormatInt(int64(curr), 8))
		return oct
	} else if val == "bksp" {
		s := strconv.Itoa(curr)
		if len(s) == 1 {
			return 0
		} else {
			n, e := strconv.Atoi(s[:(len(s) - 1)])
			if e != nil {
				log.Fatalf("oops")
			}

			return n
		}
	} else {
		return curr
	}
}

func generate(ixns []string, curr int, seen map[int]bool) {
	if seen[curr] {
		return
	}

	seen[curr] = true

	for _, ixn := range ixns {
		next := map_ixn(ixn, curr)

		if next > 9999 {
			continue
		}

		generate(ixns, next, seen)
	}
}

func main() {
	input := "[1] [*6] [8] [0->5] [/3] [oct] [bksp] [1->9] [*7]"
	ixns := strings.Fields(input)

	seen := make(map[int]bool)

	generate(ixns, 0, seen)

	var sum int
	for n := range seen {
		sum += n
	}

	fmt.Println(sum)
}
