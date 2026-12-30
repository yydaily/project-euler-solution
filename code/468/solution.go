package main

import "fmt"

func solve(n int) int64 {
	const mod = 1000000993
	index := make([]int32, n+1)
	primes := []int{1}
	// Store the smallest prime factor as its index in the prime list.
	for p := 2; p <= n; p++ {
		if index[p] != 0 {
			continue
		}
		index[p] = int32(len(primes))
		primes = append(primes, p)
		if p <= n/p {
			for k := p * p; k <= n; k += p {
				if index[k] == 0 {
					index[k] = index[p]
				}
			}
		}
	}
	size := 1
	for size < len(primes) {
		size *= 2
	}
	primes = append(primes, n+1)
	prod, weight := make([]int64, 2*size), make([]int64, 2*size)
	for i := range prod {
		prod[i] = 1
	}
	for i := 0; i < len(primes)-1; i++ {
		weight[size+i] = int64(primes[i+1] - primes[i])
	}
	for i := size - 1; i > 0; i-- {
		weight[i] = weight[2*i] + weight[2*i+1]
	}

	// Stop below the first ancestor shared with the next changed leaf.
	pull := func(node, next int) {
		for node != 0 && node^next > 1 {
			node /= 2
			left := 2 * node
			prod[node] = prod[left] * prod[left+1] % mod
			weight[node] = (weight[left] + prod[left]*weight[left+1]) % mod
			next /= 2
		}
	}

	total := int64(2 * n)
	for r := 1; r <= n/2; r++ {
		a, b, pending := n-r+1, r, 0
		for a > 1 || b > 1 {
			i := index[a]
			if a == 1 || (b > 1 && index[b] < i) {
				i = index[b]
			}
			p, node := primes[i], size+int(i)
			value := prod[node]
			for a%p == 0 {
				value *= int64(p)
				a /= p
			}
			for b%p == 0 {
				value /= int64(p)
				b /= p
			}
			if value == prod[node] {
				continue
			}
			// The leaf stores the exact prime power, at most n.
			prod[node] = value
			weight[node] = value * int64(primes[i+1]-p) % mod
			pull(pending, node)
			pending = node
		}
		pull(pending, 0)
		total += weight[1]
		if 2*r != n {
			total += weight[1]
		}
	}
	return total % mod
}

func main() { fmt.Println(solve(11111111)) }
