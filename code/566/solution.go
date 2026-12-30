package main

import (
	"fmt"
	"math"
)

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func partition(a, b, c int64) [4]int {
	root := int64(math.Sqrt(float64(c)))
	t, d, m := root, int64(1), int64(0)
	var p, q, u, v int64 = 0, 1, 0, 1
	for t*q+u <= 100000000000000 {
		q, u = t*q+u, q
		p, v = t*p+v, p
		m = d*t - m
		d = (c - m*m) / d
		if d == 0 {
			break
		}
		t = (root + m) / d
	}
	n, x := a*b*q, b*q
	y, z := x+a*q, x+a*q+p*a*b
	count := [4]int{1, 1, 1, 1}
	for _, i := range []int64{n - z, n - z + x, n - z + y} {
		for i != x && i != y && i != z {
			switch {
			case i < x:
				count[0]++
				i = n - z + x - i
			case i < y:
				count[1]++
				i = n - z + x + y - i
			case i < z:
				count[2]++
				i = n + y - i
			default:
				count[3]++
				i -= z
			}
		}
	}
	size := int64(count[0] + count[1] + count[2] + count[3])
	if d != 0 && (2*size+4)*a*b >= q {
		panic("precision")
	}
	return count
}

func firstShift(sign, block []byte, prefix []int, r int) int64 {
	n := len(sign)
	start, j := 0, 0
	if r == 0 {
		start = 1
	}
	for i := start; i < 2*n; i++ {
		bit := sign[i%n]
		if int(block[i%n]) < r {
			bit ^= 1
		}
		for j > 0 && sign[j] != bit {
			j = prefix[j-1]
		}
		if sign[j] == bit {
			j++
		}
		if j == n {
			return int64(i + 1 - n)
		}
	}
	return -1
}

func flips(a, b, c int64) int64 {
	count := partition(a, b, c)
	x := count[0]
	y := x + count[1]
	z, rest := y+count[2], count[3]
	n := z + rest
	seen := make([]bool, n)
	sign, block, prefix := make([]byte, 2*n), make([]byte, 2*n), make([]int, 2*n)
	step := int64(1)
	var times [3]int64
	for start := 0; start < n; start++ {
		if seen[start] {
			continue
		}
		i, parity, size := start, 0, 0
		for {
			seen[i] = true
			sign[size] = byte(parity)
			if i < z {
				parity ^= 1
			}
			switch {
			case i < x:
				block[size] = 0
				i = rest + x - 1 - i
			case i < y:
				block[size] = 1
				i = rest + x + y - 1 - i
			case i < z:
				block[size] = 2
				i = rest + y + z - 1 - i
			default:
				block[size] = 3
				i -= z
			}
			size++
			if i == start && parity == 0 {
				break
			}
		}
		for i = 1; i < size; i++ {
			j := prefix[i-1]
			for j > 0 && sign[i] != sign[j] {
				j = prefix[j-1]
			}
			if sign[i] == sign[j] {
				j++
			}
			prefix[i] = j
		}
		// A cyclic period must tile the whole word.
		period := int64(size - prefix[size-1])
		if int64(size)%period != 0 {
			period = int64(size)
		}
		next := step / gcd(step, period) * period
		for r := 1; r <= 2; r++ {
			if times[r] < 0 {
				continue
			}
			shift := firstShift(sign[:size], block, prefix, r)
			if shift < 0 {
				times[r] = -1
				continue
			}
			k := times[r]
			for k < next && k%period != shift {
				k += step
			}
			if k < next {
				times[r] = k
			} else {
				times[r] = -1
			}
		}
		step = next
	}
	best := 3 * step
	for r := 1; r <= 2; r++ {
		if times[r] >= 0 {
			best = min(best, 3*times[r]+int64(r))
		}
	}
	return best
}

func solve(n int64) int64 {
	var total int64
	for c := int64(11); c <= n; c++ {
		for b := int64(10); b < c; b++ {
			for a := int64(9); a < b; a++ {
				total += flips(a, b, c)
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(53)) }
