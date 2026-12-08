package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

func part1(g map[string][]node) []int {
	dp := map[string][]int{}
	dfs("SHOVEL", g, dp, map[string]struct{}{})
	return dp["SHOVEL"]
}

func part2(g map[string][]node) []int {
	dp := map[string][]int{}
	defer func() {
		fmt.Println("dp: ", dp)
	}()
	dfs("X", g, dp, map[string]struct{}{})
	return dp["X"]
}

func dfs(id string, g map[string][]node, dp map[string][]int, onStack map[string]struct{}) {
fmt.Println(id)
	if _, ok := onStack[id]; ok {
		return
	}
	onStack[id] = struct{}{}
	defer func() {
		delete(onStack, id)
	}()
outer:
	for _, n := range g[id] {
		if _, ok := dp[id]; ok {
			break
		}
		for _, dependency := range n.dependencies {
	if _, ok := onStack[dependency]; ok {
		continue outer
	}
			dfs(dependency, g, dp, onStack)
		}
		deps := make([][]int, 0, len(n.dependencies))
		for _, dependency := range n.dependencies {
			if _, ok := dp[dependency]; !ok {
				continue outer
			}
			deps = append(deps, dp[dependency])
		}
		ret := n.formula(deps)
		dp[id] = ret
	}
}

func main() {
	g := map[string][]node{}
	for _, line := range strings.Split(input, "\n") {
		{
			j := strings.Index(line, "is at")
			if j != -1 {
				var id string
				var x, y int
				fmt.Sscanf(line, "%s is at %d,%d", &id, &x, &y)
				g[id] = append(g[id], node{
					formula: func(deps [][]int) []int {
						return []int{x, y}
					},
				})
			}
		}
		{
			j := strings.Index(line, "from")
			if j != -1 {
				var id, depId string
				var x, y int
				fmt.Sscanf(line, "%s is %d,%d from %s", &id, &x, &y, &depId)
				g[id] = append(g[id], node{
					dependencies: []string{depId},
					formula: func(deps [][]int) []int {
						fmt.Println(id, depId)
						return []int{x + deps[0][0], y + deps[0][1]}
					},
				})
				g[depId] = append(g[depId], node{
					dependencies: []string{id},
					formula: func(deps [][]int) []int {
						fmt.Println(depId, id, deps)
						return []int{deps[0][0] - x, deps[0][1] - y}
					},
				})
			}
		}
		{
			j := strings.Index(line, "is between")
			if j != -1 {
				var id, depId1, depId2 string
				fmt.Sscanf(line, "%s is between %s and %s", &id, &depId1, &depId2)
				g[id] = append(g[id], node{
					dependencies: []string{depId1, depId2},
					formula: func(deps [][]int) []int {
						return []int{(deps[0][0] + deps[1][0]) / 2, (deps[0][1] + deps[1][1]) / 2}
					},
				})
				g[depId1] = append(g[depId1], node{
					dependencies: []string{id, depId2},
					formula: func(deps [][]int) []int {
						return []int{2*deps[0][0] - deps[1][0], 2*deps[0][1] - deps[1][1]}
					},
				})
				g[depId2] = append(g[depId2], node{
					dependencies: []string{id, depId1},
					formula: func(deps [][]int) []int {
						return []int{2*deps[0][0] - deps[1][0], 2*deps[0][1] - deps[1][1]}
					},
				})
			}
		}
	}
	fmt.Println("Part 1: ", part1(g))
	fmt.Println("Part 2: ", part2(g))
}

type node struct {
	dependencies []string
	formula      func([][]int) []int
}
