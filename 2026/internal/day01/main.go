package day01

import (
	"bufio"
	"bytes"
	"cmp"
	"fmt"
	"io"
	"slices"
	"strconv"
	"time"

	"github.com/rileyraschke/adventofcode/2026/internal/util"
)

const PROC_PREFIX = "day01"

type CacheEntry struct {
	Val       int
	Occurance int
}

type MaxCache struct {
	cData []*CacheEntry
}

func NewMaxCache(size int) *MaxCache {
	c := make([]*CacheEntry, size)
	for idx := range c {
		c[idx] = &CacheEntry{0, 0}
	}
	return &MaxCache{
		cData: c,
	}
}

func (c *MaxCache) EvalEntry(e *CacheEntry) {
	var exists bool = false
	for idx, v := range c.cData {
		if v.Val == e.Val {
			c.cData[idx] = e
			exists = true
			break
		}
	}
	if !exists {
		if c.cData[0].Occurance < e.Occurance {
			c.cData[0] = e
		}
		// sort cache by smallest to largest occurance
		slices.SortFunc(c.cData, func(a, b *CacheEntry) int {
			return cmp.Compare(a.Occurance, b.Occurance)
		})
	}
}

func (c *MaxCache) Dump() {
	util.DumpJson(c.cData)
}

func (c *MaxCache) Solution() int {
	v := 1
	for _, x := range c.cData {
		v *= x.Val
	}
	return v
}

func Run(inStream *bytes.Reader) error {
	// initial approach with caching
	err := part1withCache(inStream)
	if err != nil {
		return err
	}
	inStream.Seek(0, io.SeekStart)
	return part1and2sort(inStream)
}

func part1withCache(inStream *bytes.Reader) error {
	timer := time.Now()
	scanner := bufio.NewScanner(inStream)
	hitMap := make(map[int]int, 0)
	c := NewMaxCache(3)
	for scanner.Scan() {
		line := scanner.Text()
		v, err := strconv.Atoi(line)
		if err != nil {
			return err
		}
		hitMap[v]++
		c.EvalEntry(&CacheEntry{v, hitMap[v]})
		//c.Dump()
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	//c.Dump()
	fmt.Println("Day 1 - Part 1: single pass with cache")
	fmt.Printf("part1 - Solution: %d\n", c.Solution())
	fmt.Printf("\tcompleted in: %s\n", time.Since(timer))
	return nil
}
func part1and2sort(inStream *bytes.Reader) error {
	timer := time.Now()
	scanner := bufio.NewScanner(inStream)
	hitMap := make(map[int]int, 0)
	for scanner.Scan() {
		line := scanner.Text()
		v, err := strconv.Atoi(line)
		if err != nil {
			return err
		}
		hitMap[v]++
	}
	if err := scanner.Err(); err != nil {
		return err
	}

	var mcI = 0
	mc := make([]*CacheEntry, len(hitMap))
	for k, v := range hitMap {
		mc[mcI] = &CacheEntry{k, v}
		mcI++
	}
	slices.SortFunc(mc, func(a, b *CacheEntry) int {
		return cmp.Compare(a.Occurance, b.Occurance)
	})

	endIdx := len(mc)
	s1 := mc[endIdx-1].Val * mc[endIdx-2].Val * mc[endIdx-3].Val
	s2 := mc[0].Val * mc[1].Val * mc[2].Val
	fmt.Println("Day 1 - Part 1+2: mapped and sorted")
	fmt.Printf("part1 - Solution: %d\n", s1)
	fmt.Printf("part2 - Solution: %d\n", s2)
	fmt.Printf("\tcompleted in: %s\n", time.Since(timer))
	return nil
}
