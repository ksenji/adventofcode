package main

import (
	_ "embed"
	"fmt"
	"math"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	fmt.Println(part1())
	fmt.Println(part2())
}

func part1() int {
	g := map[int][]int{}
	for _, line := range strings.Split(input, "\n") {
		j := strings.IndexByte(line, '-')
		u, _ := strconv.ParseInt(line[:j], 10, 32)
		for _, vStr := range strings.Split(line[j+1:], ",") {
			v, _ := strconv.ParseInt(vStr, 10, 32)
			g[int(u)] = append(g[int(u)], int(v))
			g[int(v)] = append(g[int(v)], int(u))
		}
	}

	var edges []int
	for u := range g {
		if len(g[u]) == 2 {
			edges = append(edges, u)
		}
	}
	distances := make([]map[int]int, 0, len(edges))
	for _, edge := range edges {
		distances = append(distances, bfs(edge, g))
	}
outer:
	for k, v := range distances[0] {
		for i := 1; i < len(distances); i++ {
			if distances[i][k] != v {
				continue outer
			}
		}
		return k
	}
	return -1
}

func part2() []int {
	g := map[int][]int{}
	for _, line := range strings.Split(input, "\n") {
		j := strings.IndexByte(line, '-')
		u, _ := strconv.ParseInt(line[:j], 10, 32)
		for _, vStr := range strings.Split(line[j+1:], ",") {
			v, _ := strconv.ParseInt(vStr, 10, 32)
			g[int(u)] = append(g[int(u)], int(v))
			g[int(v)] = append(g[int(v)], int(u))
		}
	}
	var edges []int
	for u := range g {
		if len(g[u]) == 2 {
			edges = append(edges, u)
		}
	}
	{
		for _, edge := range edges {
			distances := bfs(edge, g)
			fmt.Println(edge, "->", distances[1], distances[2], distances[3], distances[2026])
		}
	}
	distances := bfs(2026, g)
	// 1 -> 47, 30
	// 2 -> 29, 59
	// 3 -> 56, 35

	xd := []int{47, 29, 56}
	yd := []int{30, 59, 35}
	xmin := math.MaxInt32
	xmax := math.MinInt32
	ymin := math.MaxInt32
	ymax := math.MinInt32

	for _, u := range []int{1, 2, 3} {
		for _, d := range xd {
			xmin = min(xmin, d-distances[u])
			xmax = max(xmax, d-distances[u])
		}
		for _, d := range yd {
			ymin = min(ymin, d-distances[u])
			ymax = max(ymax, d-distances[u])
		}
	}
	fmt.Println(distances[1], distances[2], distances[3])
	fmt.Println(xmin, xmax, ymin, ymax)
	for x := xmin; x <= xmax; x++ {
	outer:
		for y := ymin; y <= ymax; y++ {
			for i, u := range []int{1, 2, 3} {
				if abs(x-xd[i])+abs(y-yd[i]) != distances[u] {
					continue outer
				}
			}
			fmt.Println("Potential: ", []int{x, y})
		}
	}
	return nil
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func bfs(u int, g map[int][]int) map[int]int {
	q := []int{u}
	distances := map[int]int{}
	step := -1
	for len(q) > 0 {
		n := len(q)
		step++
		for n > 0 {
			h := q[0]
			q = q[1:]
			n--
			if _, ok := distances[h]; ok {
				continue
			}
			distances[h] = step
			q = append(q, g[h]...)
		}
	}
	return distances
}
