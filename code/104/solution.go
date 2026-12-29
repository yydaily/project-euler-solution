package main

import "fmt"

func pandigital(n int64) bool {
	mask := 0
	for ; n > 0; n /= 10 {
		bit := 1 << (n % 10)
		if mask&bit != 0 {
			return false
		}
		mask |= bit
	}
	return mask == 0x3fe
}

type bounds struct{ lo, hi int64 }

func (b *bounds) scaleDown() {
	b.lo /= 10
	b.hi = (b.hi + 9) / 10
}

func (b bounds) leading() int64 {
	for b.hi >= 1_000_000_000 {
		b.lo /= 10
		b.hi /= 10
	}
	if b.lo != b.hi {
		panic("ambiguous leading digits")
	}
	return b.lo
}

func main() {
	prev, tail := int64(1), int64(1)
	a, b := bounds{1, 1}, bounds{1, 1}
	for n := 3; ; n++ {
		prev, tail = tail, (prev+tail)%1_000_000_000
		a, b = b, bounds{a.lo + b.lo, a.hi + b.hi}
		// Keep both consecutive terms on the same decimal scale.
		if b.hi >= 1_000_000_000_000_000_000 {
			a.scaleDown()
			b.scaleDown()
		}
		if tail%9 == 0 && pandigital(tail) && pandigital(b.leading()) {
			fmt.Println(n)
			return
		}
	}
}
