package main

import (
	_ "embed"
	"fmt"
	"sort"
	"strings"
)

//go:embed input.txt
var input string

func part1(program string) int {
	states := "roygbv"
	m := make(map[byte]int, len(states))
	for i := range states {
		m[states[i]] = i
	}
	var distances [26][26]int
	for i := range states {
		for j := range states {
			if i == j {
				distances[states[i]-'a'][states[j]-'a'] = len(states)
				continue
			}
			distances[states[i]-'a'][states[j]-'a'] = (m[states[j]] - m[states[i]] + len(states)) % len(states)
		}
	}

	ret := 0
	state := 'r'
	for _, ch := range program {
		ret += distances[state-'a'][ch-'a']
		state = ch
	}
	return ret
}

func part2(program string) int {
	states := "rvbgyo"
	b := []byte(program)
	sort.Slice(b, func(i, j int) bool {
		return strings.IndexByte(states, b[i]) < strings.IndexByte(states, b[j])
	})
	return part1(string(b))
}

func main() {
	fmt.Println("Part 1: ", part1(input))
	fmt.Println("Part 2: ", part2(input))
}
