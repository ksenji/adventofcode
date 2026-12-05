package main

import (
	"fmt"
)

func main() {
	fmt.Println(part1())
	fmt.Println(part2())
}

//[0->3] [/2] [9] [bksp] [oct] [*5] [1->9] [4] [*7]
// [9] [*9] [/2] [1->9] [oct] [bksp]

func part1() int {
	m := map[int]struct{}{}
	var dfs func(buttons int, arr []int, out map[int]struct{})
	dfs = func(buttons int, arr []int, out map[int]struct{}) {
		if len(arr) > 3 {
			return
		}
		out[compute(arr)] = struct{}{}
		for i := range buttons {
			dfs(buttons, append(arr, i), out)
		}
	}
	dfs(9, nil, m)
	ret := 0
	for k := range m {
		ret += k
	}
	return ret
}

func part2() int {
	m := map[int]struct{}{}
	var dfs func(buttons int, arr []int, out map[int]struct{})
	dfs = func(buttons int, arr []int, out map[int]struct{}) {
		num := compute(arr)
		if num > 9999 {
			return
		}

		if _, ok := out[num]; ok {
			return
		}
		out[num] = struct{}{}
		for i := range buttons {
			dfs(buttons, append(arr, i), out)
		}
	}
	dfs(9, nil, m)
	ret := 0
	for k := range m {
		ret += k
	}
	return ret
}

func compute(arr []int) int {
	ret := 0
	for _, op := range arr {
		switch op {
		//[0->3] [/2] [9] [bksp] [oct] [*5] [1->9] [4] [*7]
		case 0:
			ret = swapDigits(ret, 0, 3)
		case 1:
			ret /= 2
		case 2:
			ret *= 10
			ret += 9
		case 3: //bksp
			ret /= 10
		case 4: //oct
			ret = octal(ret)

		case 5:
			ret *= 5
		case 6:
			ret = swapDigits(ret, 1, 9)
		case 7:
			ret *= 10
			ret += 4
		case 8:
			ret *= 7
		}
	}
	return ret
}

func swapDigits(num int, a, b int) int {
	pow := 1
	ret := 0
	for num >= 0 {
		rem := num % 10
		if rem == a {
			rem = b
		}
		ret += rem * pow
		pow *= 10
		num /= 10
		if num == 0 {
			break
		}
	}
	return ret
}

func octal(num int) int {
	pow := 1
	ret := 0
	for num > 0 {
		rem := num % 8
		ret += rem * pow
		pow *= 10
		num /= 8
	}
	return ret
}
