// You can edit this code!
// Click here and start typing.
package main

import (
	"fmt"
	"math"
)

func main() {
	seed := "qwdbpkgr"
	fmt.Println(part1(seed))
	fmt.Println(part2(seed))
}

func part1(seed string) string {
	var b []byte
	for i := range 16 {
		b = append(b, dfs(seed, i+1614))
	}
	return string(b)
}

func part2(seed string) string {
	var b []byte
	for i := range 16 {
		b = append(b, dfs(seed, i+1614+100000000000000))
	}
	return string(b)
}

func dfs(seed string, pos int /* 1 indexed */) byte {
	if pos <= len(seed) {
		return seed[pos-1]
	}
	lo, hi := 1, 2*int(math.Sqrt(float64(pos)))
	ret := hi
	for lo <= hi {
		m := lo + (hi-lo)>>1
		if len(seed)+m*(m+1)/2 >= pos {
			ret = min(ret, m)
			hi = m - 1
			continue
		}
		lo = m + 1
	}
	return dfs(seed, ret+len(seed)+(ret*(ret+1)>>1)-pos)
}
