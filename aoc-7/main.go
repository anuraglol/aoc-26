package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type Point struct {
	X int
	Y int
}

type DefinitionType int

const (
	Absolute DefinitionType = iota
	Relative
	Between
)

type Definition struct {
	Type DefinitionType

	Point Point // Absolute coordinates

	From   string // Relative dependency
	DX, DY int    // Relative offset

	A, B string // Between dependencies
}

var (
	absoluteRegex = regexp.MustCompile(`^(\w+) is at (-?\d+),(-?\d+)$`)
	relativeRegex = regexp.MustCompile(`^(\w+) is ([+-]\d+),([+-]\d+) from (\w+)$`)
	betweenRegex  = regexp.MustCompile(`^(\w+) is between (\w+) and (\w+)$`)
)

func parse(line string) (string, Definition, error) {
	line = strings.TrimSpace(line)

	if m := absoluteRegex.FindStringSubmatch(line); m != nil {
		x, _ := strconv.Atoi(m[2])
		y, _ := strconv.Atoi(m[3])

		return m[1], Definition{
			Type:  Absolute,
			Point: Point{X: x, Y: y},
		}, nil
	}

	if m := relativeRegex.FindStringSubmatch(line); m != nil {
		dx, _ := strconv.Atoi(m[2])
		dy, _ := strconv.Atoi(m[3])

		return m[1], Definition{
			Type: Relative,
			From: m[4],
			DX:   dx,
			DY:   dy,
		}, nil
	}

	if m := betweenRegex.FindStringSubmatch(line); m != nil {
		return m[1], Definition{
			Type: Between,
			A:    m[2],
			B:    m[3],
		}, nil
	}

	return "", Definition{}, fmt.Errorf("invalid instruction: %s", line)
}

func calcPoint(d *Definition, points map[string]Point) *Point {
	switch d.Type {
	case Absolute:
		return &Point{
			X: d.Point.X,
			Y: d.Point.Y,
		}
	case Relative:
		v, ok := points[d.From]
		if !ok {
			return nil
		}

		return &Point{
			X: d.DX + v.X,
			Y: d.DY + v.Y,
		}
	default:
		a, ok1 := points[d.A]
		b, ok2 := points[d.B]
		if !ok1 || !ok2 {
			return nil
		}

		return &Point{
			X: (a.X + b.X) / 2,
			Y: (a.Y + b.Y) / 2,
		}
	}
}

func main() {
	res, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer res.Close()

	definitions := map[string]Definition{}
	points := map[string]Point{}

	scanner := bufio.NewScanner(res)
	for scanner.Scan() {
		name, def, err := parse(scanner.Text())
		if err != nil {
			log.Fatal(err)
		}

		definitions[name] = def
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	for name, def := range definitions {
		if def.Type == Absolute {
			points[name] = def.Point
		}
	}

	for {
		if _, ok := points["SHOVEL"]; ok {
			break
		}

		progress := false

		for name, def := range definitions {
			if _, ok := points[name]; ok {
				continue
			}

			p := calcPoint(&def, points)
			if p != nil {
				points[name] = *p
				progress = true
			}
		}

		if !progress {
			log.Fatal("could not resolve SHOVEL: unresolved dependencies")
		}
	}

	fmt.Printf("coordinatates of shovel are: %d, %d", points["SHOVEL"].X, points["SHOVEL"].Y)
}
