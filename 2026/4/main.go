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
		for i := range ret {
			j := i
			prev := barcode[j]
			j += ret
			for j < len(barcode) {
				cur := barcode[j]
				j += ret
				if prev == '?' {
					prev = cur
					continue
				}
				if cur == '?' {
					continue
				}
				if prev != cur {
					continue outer
				}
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
	var barcode string
	for _, line := range strings.Split(input, "\n") {
		barcode += line
	}
	return part1(barcode)
}

func main() {
	fmt.Println("Part 1: ", part1(input))
	fmt.Println("Part 2: ", part2(input))
}
