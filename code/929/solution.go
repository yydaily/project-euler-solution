package main

import "fmt"

const (
	mod int64 = 1111124111
	p1  int64 = 998244353
	p2  int64 = 1004535809
	p3  int64 = 469762049
)

func power(a, e, p int64) int64 {
	result := int64(1)
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			result = result * a % p
		}
		a = a * a % p
	}
	return result
}

func transform(a []int64, p int64, inverse bool) {
	size := len(a)
	for i, j := 1, 0; i < size; i++ {
		bit := size / 2
		for j&bit != 0 {
			j ^= bit
			bit /= 2
		}
		j ^= bit
		if i < j {
			a[i], a[j] = a[j], a[i]
		}
	}
	for half := 1; half < size; half *= 2 {
		step := (p - 1) / int64(2*half)
		if inverse {
			step = p - 1 - step
		}
		root := power(3, step, p)
		for i := 0; i < size; i += 2 * half {
			w := int64(1)
			for j := i; j < i+half; j++ {
				x, y := a[j], a[j+half]*w%p
				a[j], a[j+half] = x+y, x-y
				if a[j] >= p {
					a[j] -= p
				}
				if a[j+half] < 0 {
					a[j+half] += p
				}
				w = w * root % p
			}
		}
	}
	if inverse {
		scale := power(int64(size), p-2, p)
		for i := range a {
			a[i] = a[i] * scale % p
		}
	}
}

// Return one half of the cyclic convolution of length 2*m.
func product(a, b []int64, m, start int) []int64 {
	var residues [3][]int64
	for j, p := range []int64{p1, p2, p3} {
		x, y := make([]int64, 2*m), make([]int64, 2*m)
		for i := 0; i < len(a) && i < 2*m; i++ {
			x[i] = a[i] % p
		}
		for i := 0; i < m; i++ {
			y[i] = b[i] % p
		}
		transform(x, p, false)
		transform(y, p, false)
		for i := range x {
			x[i] = x[i] * y[i] % p
		}
		transform(x, p, true)
		residues[j] = x[start : start+m]
	}
	invP, invPQ := power(p1, p2-2, p2), power(p1*p2%p3, p3-2, p3)
	result := make([]int64, m)
	for i := range result {
		x, y, z := residues[0][i], residues[1][i], residues[2][i]
		t := (y - x + p2) * invP % p2
		pair := x + p1*t
		u := (z - pair%p3 + p3) * invPQ % p3
		result[i] = (pair + (p1*p2%mod)*u) % mod
	}
	return result
}

func solve(n int) int64 {
	size := 1
	for size <= n {
		size *= 2
	}
	coeff, f := make([]int64, size), make([]int64, size)
	var prev, term int64 = 0, 1
	for k := 1; k <= n; k++ {
		for j := k; j <= n; j += k {
			coeff[j] += term
		}
		prev, term = term, (prev-term+mod)%mod
	}
	for i := 1; i <= n; i++ {
		coeff[i] %= mod
	}

	// Extend the inverse of 1-coeff from m to 2*m terms.
	f[0] = 1
	for m := 1; m < size; m *= 2 {
		residual := product(coeff, f, m, m)
		high := product(residual, f, m, 0)
		copy(f[m:2*m], high)
	}
	return f[n]
}

func main() { fmt.Println(solve(100000)) }
