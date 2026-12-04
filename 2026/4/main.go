package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

func computeMinCost(barcode string) int {
	ret := 0
outer:
	for {
		ret++
		grid := make([][]byte, 0, ret)
		for i := 0; i < len(barcode); i += ret {
			arr := []byte(barcode[i:min(i+ret, len(barcode))])
			for len(arr) < ret {
				arr = append(arr, '?')
			}
			grid = append(grid, arr)
		}
		for c := range grid[0] {
			set := map[byte]struct{}{}
			for r := range grid {
				if grid[r][c] == '?' {
					continue
				}
				set[grid[r][c]] = struct{}{}
			}
			if len(set) > 1 {
				continue outer
			}
		}
		break
	}
	return ret
}

func part1(input string) int {
	ret := 0
	for _, line := range strings.Split(input, "\n") {
		ret += computeMinCost(line)
	}
	return ret
}

func part2(input string) int {
	return part1(strings.ReplaceAll(input, "\n", ""))
}

func main() {
	fmt.Println("Part 1: ", part1(input))
	fmt.Println("Part 2: ", part2(input))
}
