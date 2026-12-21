package main

import (
	"fmt"
	"math"
	"sort"
)

const mod int64 = 1234567891

type pile struct {
	age int
	row []int
}

func solve(n int, rounds int64) int64 {
	var piles []pile
	total := 0
	for i := 2; i <= n; i++ {
		var row []int
		v := i
		for p := 2; v > 1; p++ {
			if p*p > v {
				p = v
			}
			for v%p == 0 {
				row = append(row, p)
				v /= p
				total++
			}
		}
		piles = append(piles, pile{0, row})
	}
	cap := int(math.Sqrt(float64(2*total))) + 1
	for t := int64(0); ; t++ {
		if t == rounds {
			var sum int64
			for _, p := range piles {
				v := int64(1)
				for _, x := range p.row[p.age:] {
					v = v * int64(x) % mod
				}
				sum = (sum + v) % mod
			}
			return sum
		}
		row := make([]int, len(piles))
		next := piles[:0]
		for i, p := range piles {
			row[i] = p.row[p.age]
			p.age++
			if p.age < len(p.row) {
				next = append(next, p)
			}
		}
		sort.Ints(row)
		piles = append(next, pile{0, row})
		now := t + 1
		if now < int64(n) || now%2048 != 0 {
			continue
		}
		// Each slot k has k phases. Missing factors sort last.
		slots := make([][]int, cap+1)
		for k := 1; k <= cap; k++ {
			slots[k] = make([]int, k)
			for i := range slots[k] {
				slots[k][i] = n + 1
			}
		}
		stable := true
		for _, p := range piles {
			if len(p.row) > cap {
				stable = false
				break
			}
			for k := p.age + 1; k <= len(p.row); k++ {
				slots[k][p.age] = p.row[k-1]
			}
		}
		last := 0
		for k := 1; k <= cap; k++ {
			high := 0
			for _, x := range slots[k] {
				if x < last {
					stable = false
				}
				if x > high {
					high = x
				}
			}
			last = high
		}
		if !stable {
			continue
		}
		var answer int64
		for age := 0; age < cap; age++ {
			v := int64(1)
			active := false
			for k := age + 1; k <= cap; k++ {
				phase := ((now+int64(age)-rounds)%int64(k) + int64(k)) % int64(k)
				p := slots[k][phase]
				if p > n {
					break
				}
				v = v * int64(p) % mod
				active = true
			}
			if active {
				answer += v
			}
		}
		return answer % mod
	}
}

func main() {
	fmt.Println(solve(10000, 10000000000000000))
}
