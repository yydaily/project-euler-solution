package main

import (
	"fmt"
	"math"
)

func ceilRoot(x int64) int64 {
	s := int64(math.Sqrt(float64(x)))
	if s*s < x {
		return s + 1
	}
	return s
}

func signAt(i, inner, outer int64) int64 {
	width := ceilRoot(outer-i*i) - ceilRoot(inner-i*i)
	return 1 - 2*(width&1)
}

func turns(n int64) int64 {
	if n == 5 {
		return 3
	} // (3,3), (3,4), (4,3)
	inner, outer := (n-1)*(n-1), n*n
	if n%2 != 0 {
		// Row zero has odd weight. An even row certifies impossibility.
		for i := int64(1); i < n; i++ {
			if signAt(i, inner, outer) == 1 {
				return 0
			}
		}
		panic("no parity obstruction")
	}

	h := ceilRoot(inner/2 + 1)
	var cells, odd, correction int64
	prevLeft, prevSign := h, int64(0)
	for i := h; i < n; i++ {
		left := ceilRoot(inner - i*i)
		right := ceilRoot(outer - i*i)
		width := min(h, right) - left
		parity := (right - left) & 1
		sign := 1 - 2*parity
		// Each overlap identifies one low column of degree two.
		overlap := min(h, right) - prevLeft
		correction += 2*overlap*(prevSign+sign) - sign*width
		cells += width
		odd += parity
		prevLeft, prevSign = left, sign
	}
	odd += 2*h - cells

	var corner int64
	for i := h; i*i+h*h < outer; i++ {
		for j := h; i*i+j*j < outer; j++ {
			corner += signAt(i, inner, outer) * signAt(j, inner, outer)
		}
	}
	return 2*odd*(n-odd) + 2*correction + corner
}

func main() {
	var total int64
	for i := int64(3); i <= 31; i++ {
		total += turns((1 << i) - i)
	}
	fmt.Println(total)
}
