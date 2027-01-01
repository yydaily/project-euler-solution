package main

import "fmt"

var cache = map[int64]int64{}
var small = []int64{0}

func prepare(n int64) {
	split := int64(1)
	for split*split*split < n {
		split++
	}
	size := (n/split + 1) / 2
	// Entry i represents the odd number 2*i-1.
	small = make([]int64, size+1)
	if size > 0 {
		small[1] = 1
	}
	for i := int64(1); i <= size; i++ {
		mu, step := small[i], 2*i-1
		if mu != 0 {
			for j := i + step; j <= size; j += step {
				small[j] -= mu
			}
		}
		small[i] += small[i-1]
	}
}

func oddMertens(n int64) int64 {
	if (n+1)/2 < int64(len(small)) {
		return small[(n+1)/2]
	}
	if value, ok := cache[n]; ok {
		return value
	}
	total := int64(1)
	for i := int64(3); i <= n; {
		q := n / i
		count := (n/q-i)/2 + 1
		total -= count * oddMertens(q)
		i += 2 * count
	}
	cache[n] = total
	return total
}

func count(limit, kind int64) int64 {
	var total, prev int64
	for i := int64(1); i <= limit; {
		q := limit / i
		t := q
		if kind == 2 {
			t = (q + 1) / 2
		} else if kind == 4 {
			t = (q - 1) / 2
		}
		if t < 2 {
			break
		}
		end := limit / q
		curr := oddMertens(end)
		total += (curr - prev) * (t * t / 4)
		prev = curr
		i = (end + 1) | 1
	}
	return total
}

func solve(n int64) int64 {
	prepare(n + 1)
	return count(n/4+1, 1) + count(n/2+1, 2) + count(n+1, 4)
}

func main() {
	fmt.Println(solve(100000000))
}
