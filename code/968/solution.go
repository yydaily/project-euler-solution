package main

import (
	"fmt"
)

const mod = 1000000007

type edge struct{ i, j, t int }

func power(w, e int) int {
	e = (e%(mod-1) + mod - 1) % (mod - 1)
	v := 1
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			v = v * w % mod
		}
		w = w * w % mod
	}
	return v
}
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func add(bounds *[]edge, i, j, t int) bool {
	if i == -j {
		return t >= 0
	}
	if i == j {
		j = 0
		t >>= 1
	}
	if abs(i) < abs(j) {
		i, j = j, i
	}
	for k, e := range *bounds {
		if e.i == -i && e.j == -j && e.t < -t {
			return false
		}
		if e.i == i && e.j == j {
			if t < e.t {
				(*bounds)[k].t = t
			}
			return true
		}
	}
	*bounds = append(*bounds, edge{i, j, t})
	return true
}

func eliminate(n int, weights [6]int, bounds []edge) int {
	if n == 0 {
		return 1
	}
	w, total := weights[n], 0
	var edges, rest []edge
	for _, e := range bounds {
		if abs(e.i) == n {
			edges = append(edges, e)
		} else {
			rest = append(rest, e)
		}
	}
	for k, e := range edges {
		a := e.i / n
		child := append([]edge(nil), rest...)
		valid := true
		// Set x_n to this endpoint and break ties by order of appearance.
		for l, f := range edges {
			if l == k {
				continue
			}
			sign := a * (f.i / n)
			t := f.t - sign*e.t
			if sign == 1 && l < k {
				t--
			}
			if !add(&child, f.j, -sign*e.j, t) {
				valid = false
				break
			}
		}
		if !valid {
			continue
		}
		reduced := weights
		if j := abs(e.j); j != 0 {
			factor := w
			if a*e.j > 0 {
				factor = power(w, -1)
			}
			reduced[j] = weights[j] * factor % mod
		}
		exponent := a * e.t
		if a > 0 {
			exponent++
		}
		term := power(w, exponent) * eliminate(n-1, reduced, child) % mod
		total = (total + mod + a*term) % mod
	}
	return total * power(w-1, -1) % mod
}

func solve() int {
	seq := [1000]int{1, 7}
	for i := 2; i < 1000; i++ {
		seq[i] = (7*seq[i-1] + seq[i-2]*seq[i-2]) % mod
	}
	total := 0
	for k := 0; k < 1000; k += 10 {
		var bounds []edge
		index := k
		for i := 1; i <= 5; i++ {
			add(&bounds, -i, 0, 0)
			for j := i + 1; j <= 5; j++ {
				add(&bounds, j, i, seq[index])
				index++
			}
		}
		total = (total + eliminate(5, [6]int{1, 2, 3, 5, 7, 11}, bounds)) % mod
	}
	return total
}

func main() {
	fmt.Println(solve())
}
