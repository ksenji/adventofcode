package main

import (
	_ "embed"
	"fmt"
	"sort"
	"strings"
)

//go:embed input.txt
var input string

func sortByFrequency(nums []int) []int {
	m := make(map[int]int, len(nums))
	for _, num := range nums {
		m[num]++
	}
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return m[keys[i]] < m[keys[j]]
	})
	return keys
}

func part1(nums []int) int {
	nums = nums[max(0, len(nums)-3):]
	if len(nums) < 3 {
		return 0
	}
	return nums[0] * nums[1] * nums[2]
}

func part2(nums []int) int {
	nums = nums[:min(3, len(nums))]
	if len(nums) < 3 {
		return 0
	}
	return nums[0] * nums[1] * nums[2]
}

func main() {
	var nums []int
	for _, line := range strings.Split(input, "\n") {
		var num int
		fmt.Sscanf(line, "%d", &num)
		nums = append(nums, num)
	}
	keys := sortByFrequency(nums)
	fmt.Println("Part 1: ", part1(keys))
	fmt.Println("Part 2: ", part2(keys))
}
