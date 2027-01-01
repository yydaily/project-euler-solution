package main

import (
	"fmt"
	"math/big"
	"strings"
)

const mod int64 = 1000000007

func square(r int64) string {
	v := big.NewInt(r)
	return v.Mul(v, v).String()
}

func value(d []byte) int64 {
	var v int64
	for _, c := range d {
		v = (v*10 + int64(c-'0')) % mod
	}
	return v
}

func delta(s string) int64 {
	d := []byte(s)
	old := value(d)
	i := len(d) - 2
	for i >= 0 && d[i] >= d[i+1] {
		i--
	}
	if i < 0 {
		return -old
	}
	j := len(d) - 1
	for d[j] <= d[i] {
		j--
	}
	d[i], d[j] = d[j], d[i]
	for l, h := i+1, len(d)-1; l < h; l, h = l+1, h-1 {
		d[l], d[h] = d[h], d[l]
	}
	return value(d) - old
}

func visit(r, place, count int64, width, leading int, zeros string) int64 {
	s := square(r)
	if count == 1 {
		return delta(s + zeros)
	}
	pos := len(s) - width - 1
	high := 0
	if pos >= 0 {
		high = int(s[pos] - '0')
	}
	step := 2 * int(r%5)
	period := int64(5)
	if step == 0 {
		period = 1
	}
	suffix := s[pos+1:] + zeros
	var total int64
	for d := int64(0); d < period; d++ {
		if high >= leading {
			// Equal next digits may give different higher digits.
			for y := r + d*place; y < 10*place; y += period * place {
				total += visit(y, place*10, count/10, width+1, high, zeros)
			}
		} else {
			diff := delta(string(byte('0'+high)) + suffix)
			total += count / period % mod * diff % mod
			if d == 0 && pos < 0 {
				total += delta(suffix) - diff
			}
		}
		high = (high + step) % 10
	}
	return total % mod
}

func solve(k int) int64 {
	n := int64(1)
	for i := 0; i < k; i++ {
		n *= 10
	}
	x := n % mod
	total := x * (x - 1) % mod * (2*x - 1) % mod * 166666668 % mod
	for t := 0; t < k; t++ {
		n /= 10
		for r := 1; r <= 9; r++ {
			total += visit(int64(r), 10, n, 1, r*r%10, strings.Repeat("0", 2*t))
		}
	}
	return (total%mod + mod) % mod
}

func main() {
	fmt.Println(solve(16))
}
