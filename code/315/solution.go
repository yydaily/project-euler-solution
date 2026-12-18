package main

import (
	"fmt"
	"math"
	"math/bits"
)

var mask = [10]uint8{119, 36, 93, 109, 46, 107, 123, 39, 127, 111}

func digitSum(n int) int {
	sum := 0
	for ; n > 0; n /= 10 {
		sum += n % 10
	}
	return sum
}

func saved(a, b int) int {
	total := 0
	for b > 0 {
		total += 2 * bits.OnesCount8(mask[a%10]&mask[b%10])
		a /= 10
		b /= 10
	}
	return total
}

func solve() int {
	const first, end = 10000001, 20000000
	composite := make([]bool, (end-first+1)/2)
	root := int(math.Sqrt(end))
	small := make([]bool, root+1)
	for p := 3; p <= root; p += 2 {
		if small[p] {
			continue
		}
		for j := p * p; j <= root; j += 2 * p {
			small[j] = true
		}
		start := (((first + p - 1) / p) | 1) * p
		for j := start; j < end; j += 2 * p {
			composite[(j-first)/2] = true
		}
	}
	// An eight-digit input has digit sum at most 72.
	var tail [73]int
	for i := 10; i <= 72; i++ {
		s := digitSum(i)
		tail[i] = saved(i, s) + tail[s]
	}
	total := 0
	for p := first; p < end; p += 2 {
		if composite[(p-first)/2] {
			continue
		}
		s := digitSum(p)
		total += saved(p, s) + tail[s]
	}
	return total
}

func main() { fmt.Println(solve()) }
