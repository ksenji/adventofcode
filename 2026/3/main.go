package main

import (
	_ "embed"
	"fmt"
	"sort"
	"strings"
)

//go:embed input.txt
var input string

func part1(grid [][]byte) int {
	var ret int
	for r := range grid {
		for c := range grid[r] {
			if grid[r][c] != '#' {
				continue
			}
			for k := c + 1; k < len(grid[r]); k++ {
				if grid[r][k] != '#' {
					continue
				}
				s := k - c
				if len(grid) <= r+s {
					continue
				}
				if grid[r+s][c] != '#' {
					continue
				}
				if grid[r+s][k] != '#' {
					continue
				}
				ret++
			}
		}
	}
	return ret
}

type point struct {
	x, y int
}

type square struct {
	points [4]point
}

func part2(grid [][]byte) int {
	squares := map[square]struct{}{}
	for r := range grid {
		for c := range grid[r] {
			if grid[r][c] != '#' {
				continue
			}

			h, v := 0, 0
			for r1 := range grid {
				for c1 := range grid[r1] {
					if r1 == r && c1 == c {
						continue
					}

					if grid[r1][c1] != '#' {
						continue
					}
					h, v = c1-c, r1-r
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
						seen[point{rr, cc}] = struct{}{}
					}
					if len(seen) != 4 {
						continue
					}
					var points [4]point
					i := 0
					for k := range seen {
						points[i] = k
						i++
					}
					arr := points[:]
					sort.Slice(arr, func(i, j int) bool {
						a, b := arr[i], arr[j]
						if a.x !=  b.x {
							return a.x < b.x
						}
						return a.y < b.y
					})
					squares[square{points}] = struct{}{}
				}
			}
		}
	}
	return len(squares)
}

func main() {
	var grid [][]byte
	for _, line := range strings.Split(input, "\n") {
		grid = append(grid, []byte(line))
	}
	fmt.Println("Part 1: ", part1(grid))
	fmt.Println("Part 2: ", part2(grid))
}
