package day03

import (
	"bufio"
	"bytes"
	"cmp"
	"fmt"
	"maps"
	"slices"
	"time"
)

const PROC_PREFIX = "day03"

type Coord struct {
	X int
	Y int
}

type Forest struct {
	graph   [][]bool
	treeMap map[Coord]bool
}

func NewForest(inStream *bytes.Reader) (*Forest, error) {
	var g [][]bool
	t := make(map[Coord]bool)
	scanner := bufio.NewScanner(inStream)
	for scanner.Scan() {
		line := scanner.Text()
		xRow := make([]bool, len(line))
		for idx, v := range line {
			if v == '#' {
				xRow[idx] = true
				t[Coord{X: idx, Y: len(g)}] = true
			}
		}
		g = append(g, xRow)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return &Forest{
		graph:   g,
		treeMap: t,
	}, nil
}

func (f *Forest) CountSquares() int {
	var squareCount = 0
	coords := slices.Collect(maps.Keys(f.treeMap))
	slices.SortFunc(coords, func(a, b Coord) int {
		return cmp.Compare(a.X+a.Y, b.X+b.Y)
	})
	maxX := len(f.graph[0])
	maxY := len(f.graph)
	xMap := make(map[int][]int, maxX)
	yMap := make(map[int][]int, maxY)
	for _, c := range coords {
		if _, okay := xMap[c.X]; okay {
			xMap[c.X] = append(xMap[c.X], c.Y)
		} else {
			xMap[c.X] = []int{c.Y}
		}
		if _, okay := yMap[c.Y]; okay {
			yMap[c.Y] = append(yMap[c.Y], c.X)
		} else {
			yMap[c.Y] = []int{c.X}
		}
	}

	for _, c := range coords {
		for _, y := range xMap[c.X] {
			if y > c.Y {
				for _, x := range yMap[c.Y] {
					if x > c.X {
						if f.graph[y][x] && x-c.X == y-c.Y {
							/*
								fmt.Printf("(%d,%d)-(%d,%d)-(%d,%d)-(%d,%d)\n",
									c.X, c.Y,
									c.X, y,
									x, c.Y,
									x, y,
								)
							*/
							squareCount++
						}
					}
				}
			}
		}
	}
	return squareCount
}

func Run(inStream *bytes.Reader) error {
	err := part1(inStream)
	if err != nil {
		return err
	}
	/*
		inStream.Seek(0, io.SeekStart)
		return part2(inStream)
	*/
	return nil
}

func part1(inStream *bytes.Reader) error {
	timer := time.Now()
	f, err := NewForest(inStream)
	if err != nil {
		return err
	}
	fmt.Printf("%s - Part 1\n", PROC_PREFIX)
	fmt.Printf("part1 - Solution: %d\n", f.CountSquares())
	fmt.Printf("\tcompleted in: %s\n", time.Since(timer))
	return nil
}
