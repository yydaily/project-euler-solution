package main

import "fmt"

func main() {
	const limit, mod = 50000000, 1000000007
	composite := make([]bool, (limit+1)/2)
	for p := 3; p*p <= limit; p += 2 {
		if !composite[p/2] {
			for j := p * p; j <= limit; j += 2 * p {
				composite[j/2] = true
			}
		}
	}
	// Keep all three counts multiplied by scale = k! r!.
	var k, r, factor int64
	var count, boundary, total, scale int64 = 6, 6, 6, 1
	for i := int64(1); i < limit; i++ {
		if i == 1 || (i%2 == 0 && !composite[i/2]) {
			k++
			factor = k
			count = (6*count*k + boundary*r) % mod
			boundary = boundary * i % mod
		} else {
			r++
			factor = r
			count = (6*count - boundary + mod) * r % mod
			boundary = boundary * (5 * i) % mod
		}
		total = (total*factor + count) % mod
		scale = scale * factor % mod
	}
	for e := mod - 2; e > 0; e >>= 1 {
		if e&1 != 0 {
			total = total * scale % mod
		}
		scale = scale * scale % mod
	}
	fmt.Println(total)
}
