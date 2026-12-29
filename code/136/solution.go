package main

import (
	"fmt"
	"math"
)

type counts struct {
	one, three int
}

func main() {
	const n = 50_000_000 - 1
	root := int(math.Sqrt(n))
	last := root + n/(root+1)
	index := func(x int) int {
		if x <= root {
			return x
		}
		return last + 1 - n/x
	}
	bounds := make([]int, last+1)
	table := make([]counts, last+1)
	for i := 1; i <= last; i++ {
		x := i
		if i > root {
			x = n / (last + 1 - i)
		}
		bounds[i] = x
		table[i] = counts{(x - 1) / 4, (x + 1) / 4}
	}

	for p := 3; p <= root; p += 2 {
		base := table[p-1]
		if table[p] == base {
			continue
		}
		// Smaller bounds must still hold the counts before sieving by p.
		for i := last; bounds[i] >= p*p; i-- {
			q := table[index(bounds[i]/p)]
			one, three := q.one-base.one, q.three-base.three
			if p%4 == 3 {
				one, three = three, one
			}
			table[i].one -= one
			table[i].three -= three
		}
	}

	count := table[index(n)].three
	for _, factor := range []int{4, 16} {
		c := table[index(n/factor)]
		count += 1 + c.one + c.three
	}
	fmt.Println(count)
}
