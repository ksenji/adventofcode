package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

type point struct {
	x, y int
}

func (this point) isAfter(o point) bool {
	if this.x != o.x {
		return this.x > o.x
	}
	return this.y > o.y
}

type square struct {
	points [4]point
}

func partInternal(grid [][]byte, f func(h, v int) bool) int {
	ret := 0
	for r := range grid {
		for c := range grid[r] {
			if grid[r][c] != '#' {
				continue
			}

			h, v := 0, 0
			p := point{r, c}
			for r1 := r; r1 < len(grid); r1++ {
				for c1 := range grid[r1] {
					if r1 == r && c1 <= c {
						continue
					}

					if grid[r1][c1] != '#' {
						continue
					}
					h, v = c1-c, r1-r
					if !f(h, v) {
						continue
					}
					rr, cc := r, c
					dirs := [][]int{{v, h}, {h, -v}, {-v, -h}, {-h, v}}
					seen := map[point]struct{}{}
					for _, dir := range dirs {
						rr, cc = rr+dir[0], cc+dir[1]
						if rr < 0 || rr >= len(grid) {
							continue
						}
						if cc < 0 || cc >= len(grid[rr]) {
							continue
						}
						if grid[rr][cc] != '#' {
							continue
						}
						if p.isAfter(point{rr, cc}) {
							continue
						}
						seen[point{rr, cc}] = struct{}{}
					}
					if len(seen) != 4 {
						continue
					}
					ret++
				}
			}
		}
	}
	return ret
}

func part1(grid [][]byte) int {
	return partInternal(grid, func(h, v int) bool {
		return v == 0
	})
}

func part2(grid [][]byte) int {
	return partInternal(grid, func(h, v int) bool {
		return true
	})
}

func main() {
	var grid [][]byte
	for _, line := range strings.Split(input, "\n") {
		grid = append(grid, []byte(line))
	}
	fmt.Println("Part 1: ", part1(grid))
	fmt.Println("Part 2: ", part2(grid))
}
