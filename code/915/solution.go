package main

import (
	"fmt"
)

const mod int64 = 123456789

var sums [425]int64
var memo = make(map[int64]int64)

func nextTerm(value, m int64) int64 {
	x := (value + m - 1) % m
	return (x*x%m*x + 2) % m
}

func prepare() {
	var outer [33760]int64
	for i := 1; i <= 33759; i++ {
		outer[i] = nextTerm(outer[i-1], mod)
	}
	if outer[54] != outer[33759] {
		panic("outer period")
	}
	var x, atFour int64
	for i := 1; i <= 424; i++ {
		x = nextTerm(x, 33705)
		if i == 4 {
			atFour = x
		}
		index := x
		if i > 4 {
			index = 54 + (x+33705-54)%33705
		}
		sums[i] = (sums[i-1] + outer[index]) % mod
	}
	if x != atFour {
		panic("inner period")
	}
}

func prefix(n int64) int64 {
	if n <= 4 {
		return sums[n]
	}
	cycles := (n - 4) / 420
	return (sums[4+(n-4)%420] + cycles*(sums[424]-sums[4])) % mod
}

var small []int64

func prepareCounts(n int64) {
	split := int64(1)
	for split*split*split < n {
		split++
	}
	bound := n / split
	small = make([]int64, bound+1)
	for k := int64(1); k <= bound; k++ {
		small[k] = k
	}
	for p := int64(2); p <= bound; p++ {
		if small[p] != p {
			continue
		}
		for k := p; k <= bound; k += p {
			small[k] -= small[k] / p
		}
	}
	// Extending the square to side k adds two copies of phi(k).
	for k := int64(2); k <= bound; k++ {
		small[k] = small[k-1] + 2*small[k]
	}
}

func coprime(n int64) int64 {
	if n < int64(len(small)) {
		return small[n]
	}
	if v, ok := memo[n]; ok {
		return v
	}
	count := n * n
	for i := int64(2); i <= n; {
		q := n / i
		j := n / q
		count -= (j - i + 1) * coprime(q)
		i = j + 1
	}
	memo[n] = count
	return count
}

func solve(n int64) int64 {
	prepare()
	prepareCounts(n)
	var total int64
	for i := int64(1); i <= n; {
		q := n / i
		j := n / q
		total = (total + coprime(q)%mod*(prefix(j)-prefix(i-1))) % mod
		i = j + 1
	}
	return (total + mod) % mod
}

func main() {
	fmt.Println(solve(100000000))
}
