package cmd

import (
	"bufio"
	"cmp"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"slices"
	"strconv"

	"github.com/rileyraschke/adventofcode/2026/internal/config"
	"github.com/urfave/cli/v3"
)

var day01Prefix string = "day01"

func day01Cmd() *cli.Command {
	return &cli.Command{
		Name:    day01Prefix,
		Aliases: []string{"day1"},
		Usage:   "Do day 1 things",
		Flags: []cli.Flag{
			part1InFileFlag,
			part2InFileFlag,
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			slog.Info("running command", "cmd", day01Prefix, "config.Version", config.Version, "config.SourceUrl", config.SourceUrl)

			ih1, err := resolveInputHandle(day01Prefix+".1.txt", cmd.String(part1InFileFlag.Name))
			if err != nil {
				slog.Warn("No part 1 input file")
				return err
			}
			defer func() {
				if x, okay := ih1.(*os.File); okay {
					x.Close()
				}
			}()

			ih2, err := resolveInputHandle(day01Prefix+".2.txt", cmd.String(part2InFileFlag.Name))
			if err != nil {
				if cmd.String(part2InFileFlag.Name) != "" {
					// the provided file failed to be found..
					return err
				}
				// default resolution; not present yet.
				slog.Warn("No part 2 input file found")
			}
			defer func() {
				if x, okay := ih2.(*os.File); okay {
					x.Close()
				}
			}()

			if ih1 != nil {
				d1p1(ih1)
			} else {

			}
			if ih2 != nil {
				d1p2(ih2)
			}
			return err
		},
	}
}

type CacheEntry struct {
	Val       int
	Occurance int
}

type MaxCache struct {
	cData []*CacheEntry
}

func NewMaxCache(size int) *MaxCache {
	c := make([]*CacheEntry, size)
	for idx, _ := range c {
		c[idx] = &CacheEntry{0, 0}
	}
	return &MaxCache{
		cData: c,
	}
}

func (c *MaxCache) EvalEntry(e *CacheEntry) {
	for idx, v := range c.cData {
		if v.Occurance < e.Occurance {
			c.cData[idx] = e
		}
	}
	// sort cache largest to smallest
	slices.SortFunc(c.cData, func(a, b *CacheEntry) int {
		return cmp.Compare(b.Occurance, a.Occurance)
	})
}

func (c *MaxCache) Solution() int {
	v := 1
	for _, x := range c.cData {
		v *= x.Val
	}
	return v
}

func d1p1(inStream io.Reader) error {
	scanner := bufio.NewScanner(inStream)
	hitMap := make(map[int]int, 0)
	c := NewMaxCache(3)
	for scanner.Scan() {
		line := scanner.Text()
		v, err := strconv.Atoi(line)
		if err != nil {
			return err
		}
		if _, okay := hitMap[v]; okay {
			hitMap[v]++
		} else {
			hitMap[v] = 1
		}
		c.EvalEntry(&CacheEntry{v, hitMap[v]})
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	fmt.Printf("%s - Solution: %d\n", day01Prefix, c.Solution())
	return nil
}
func d1p2(inStream io.Reader) error {
	return nil
}
