package day02

import (
	"bytes"
	"cmp"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
)

const PROC_PREFIX = "day02"

const MAP_GRAPH_PATH = "roygbv"

type MapGraph struct {
	baseMap  string
	indexMap map[rune]int
}

type MapGraphOdometer struct {
	mapGraph     *MapGraph
	currPosition int
	aggregator   int
}

func NewMapGraph(g string) *MapGraph {
	iMap := make(map[rune]int, len(g))
	for idx, v := range g {
		iMap[v] = idx
	}
	return &MapGraph{
		baseMap:  g,
		indexMap: iMap,
	}
}

func NewMapGraphOdometer(g string) *MapGraphOdometer {
	return &MapGraphOdometer{
		mapGraph:     NewMapGraph(g),
		currPosition: 0,
		aggregator:   0,
	}
}

func (m *MapGraphOdometer) Travel(d rune) {
	s := m.currPosition
	n := m.mapGraph.indexMap[d]
	var dist int
	if n == s {
		dist = len(m.mapGraph.baseMap)
	} else if n > s {
		dist = n - s
	} else {
		dist = (len(m.mapGraph.baseMap) - s + n)
	}
	m.aggregator += dist
	//fmt.Printf("%s - %d\n", string(d), dist)
	m.currPosition = n
}

func (m *MapGraphOdometer) GetDistance() int {
	return m.aggregator
}

func Run(inStream *bytes.Reader) error {
	err := part1(inStream)
	if err != nil {
		return err
	}
	inStream.Seek(0, io.SeekStart)
	return part2(inStream)
	return nil
}
func part1(inStream *bytes.Reader) error {
	timer := time.Now()
	mgo := NewMapGraphOdometer(MAP_GRAPH_PATH)
	for {
		r, _, err := inStream.ReadRune()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if r != '\n' && r != '\r' {
			mgo.Travel(r)
		}
	}
	fmt.Println("Day 2 - Part 1")
	fmt.Printf("part1 - Solution: %d\n", mgo.GetDistance())
	fmt.Printf("\tcompleted in: %s\n", time.Since(timer))
	return nil
}

func part2(inStream *bytes.Reader) error {
	timer := time.Now()
	mgo := NewMapGraphOdometer(MAP_GRAPH_PATH)
	oPath, err := io.ReadAll(inStream)
	if err != nil {
		return err
	}
	sPath := strings.TrimRight(string(oPath), "\r\n")
	fmt.Printf("Old Path: %s\n", sPath)
	path := []rune(sPath)
	slices.SortFunc(path, func(a, b rune) int {
		av := mgo.mapGraph.indexMap[a]
		bv := mgo.mapGraph.indexMap[b]
		if av == 0 {
			return -1
		}
		if bv == 0 {
			return 1
		}
		return cmp.Compare(bv, av)
	})
	fmt.Printf("New Path: %s\n", string(path))
	for _, r := range path {
		if r != '\n' && r != '\r' {
			mgo.Travel(r)
		}
	}
	fmt.Println("Day 2 - Part 2")
	fmt.Printf("part2 - Solution: %d\n", mgo.GetDistance())
	fmt.Printf("\tcompleted in: %s\n", time.Since(timer))
	return nil
}
