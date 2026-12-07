package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

func eccentricity(matrix [][]int, start int) int {
	n := len(matrix)

	dist := make([]int, n)
	for i := range dist {
		dist[i] = -1
	}

	dist[start] = 0

	queue := []int{start}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for next := 0; next < n; next++ {
			if matrix[curr][next] == 1 && dist[next] == -1 {
				dist[next] = dist[curr] + 1
				queue = append(queue, next)
			}
		}
	}

	maxDist := 0

	for _, d := range dist {
		if d == -1 {
			return -1
		}

		if d > maxDist {
			maxDist = d
		}
	}

	return maxDist
}

func graphCenter(matrix [][]int, nodes []int) []int {
	minEcc := len(matrix) + 1
	var centers []int

	for i := range matrix {
		ecc := eccentricity(matrix, i)

		if ecc == -1 {
			continue
		}

		if ecc < minEcc {
			minEcc = ecc
			centers = []int{nodes[i]}
		} else if ecc == minEcc {
			centers = append(centers, nodes[i])
		}
	}

	return centers
}

func main() {
	res, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer res.Close()

	seen := map[int]int{}
	var edges [][2]int

	scanner := bufio.NewScanner(res)

	for scanner.Scan() {
		line := scanner.Text()

		arr := strings.Split(line, "-")
		from, err := strconv.Atoi(arr[0])
		if err != nil {
			log.Fatal(err)
		}

		if _, ok := seen[from]; !ok {
			seen[from] = 0
		}

		to := strings.Split(arr[1], ",")

		for _, s := range to {
			n, err := strconv.Atoi(s)
			if err != nil {
				log.Fatal(err)
			}

			if _, ok := seen[n]; !ok {
				seen[n] = 0
			}

			edges = append(edges, [2]int{from, n})
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	nodes := make([]int, 0, len(seen))

	for node := range seen {
		nodes = append(nodes, node)
	}

	sort.Ints(nodes)

	seen = make(map[int]int)

	for i, node := range nodes {
		seen[node] = i
	}

	n := len(nodes)
	matrix := make([][]int, n)

	for i := range matrix {
		matrix[i] = make([]int, n)
	}

	for _, edge := range edges {
		from := seen[edge[0]]
		to := seen[edge[1]]

		matrix[from][to] = 1
		matrix[to][from] = 1
	}

	fmt.Println(graphCenter(matrix, nodes))
}
