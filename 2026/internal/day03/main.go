package day03

import (
	"bufio"
	"bytes"
	"cmp"
	"fmt"
	"slices"
	"time"
)

const PROC_PREFIX = "day03"

type Coord struct {
	X int
	Y int
}

type Forest struct {
	graph [][]bool
	trees []Coord
}

func NewForest(inStream *bytes.Reader) (*Forest, error) {
	var g [][]bool
	trees := []Coord{}
	scanner := bufio.NewScanner(inStream)
	for scanner.Scan() {
		line := scanner.Text()
		xRow := make([]bool, len(line))
		for idx, v := range line {
			if v == '#' {
				xRow[idx] = true
				trees = append(trees, Coord{
					X: idx,
					Y: len(g),
				})
			}
		}
		g = append(g, xRow)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	slices.SortFunc(trees, func(a, b Coord) int {
		return cmp.Compare(a.X+a.Y, b.X+b.Y)
	})
	return &Forest{
		graph: g,
		trees: trees,
	}, nil
}

func (f *Forest) CountSquaresGrid() int {
	var squareCount = 0
	maxX := len(f.graph[0])
	maxY := len(f.graph)
	xMap := make(map[int][]int, maxX)
	yMap := make(map[int][]int, maxY)
	for _, c := range f.trees {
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

	for _, c := range f.trees {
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

func (f *Forest) CountSquares() int {
	maxX := len(f.graph[0]) - 1
	maxY := len(f.graph) - 1
	foundSquares := make(map[string]int)
	for _, c := range f.trees {
		for x := maxX; x >= c.X; x-- {
			for y := maxY; y >= c.Y; y-- {
				if f.graph[y][x] {
					a := x - c.X
					b := y - c.Y
					cX := (x + c.X + b) / 2
					cY := (y + c.Y - a) / 2
					dX := (x + c.X - b) / 2
					dY := (y + c.Y + a) / 2
					if (cX == c.X && cY == c.Y) || (dX == c.X && dY == c.Y) {
						continue
					}
					if cX <= maxX && dX <= maxX && cY <= maxY && dY <= maxY && cX >= 0 && dX >= 0 && cY >= 0 && dY >= 0 {
						if f.graph[cY][cX] && f.graph[dY][dX] {
							points := []Coord{
								{c.X, c.Y},
								{cX, cY},
								{dX, dY},
								{x, y},
							}
							slices.SortFunc(points, func(a, b Coord) int {
								r := cmp.Compare(a.X, b.X)
								if r == 0 {
									return cmp.Compare(a.Y, b.Y)
								}
								return r
							})
							k := fmt.Sprintf("(%d,%d)-(%d,%d)-(%d,%d)-(%d,%d)",
								points[0].X, points[0].Y,
								points[1].X, points[1].Y,
								points[2].X, points[2].Y,
								points[3].X, points[3].Y,
							)
							fmt.Println(k)
							foundSquares[k]++
						}
					}
				}
			}
		}
	}
	return len(foundSquares)
}

func Run(inStream *bytes.Reader) error {
	err := part1(inStream)
	if err != nil {
		return err
	}
	return nil
}

func part1(inStream *bytes.Reader) error {
	timer := time.Now()
	f, err := NewForest(inStream)
	if err != nil {
		return err
	}
	fmt.Printf("%s - Part 1\n", PROC_PREFIX)
	fmt.Printf("part1 - Solution: %d\n", f.CountSquaresGrid())
	fmt.Printf("part2 - Solution: %d\n", f.CountSquares())
	fmt.Printf("\tcompleted in: %s\n", time.Since(timer))
	return nil
}
