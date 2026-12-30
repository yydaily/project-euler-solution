package main

import "fmt"

func power(a, e, p int64) int64 {
	value := int64(1)
	for ; e > 0; e >>= 1 {
		if e&1 != 0 {
			value = value * a % p
		}
		a = a * a % p
	}
	return value
}
func evaluate(k, n, p int64) int64 {
	d, x := k+2, n%p
	sample, prefix, invfact := make([]int64, d+1), make([]int64, d+1), make([]int64, d+1)
	var running, fact int64 = 0, 1
	// Compute i^k once per prime, then generate composites by their least prime.
	var primes []int64
	sample[1] = 1
	for i := int64(2); i <= d; i++ {
		if sample[i] == 0 {
			primes = append(primes, i)
			sample[i] = power(i, k, p)
		}
		for _, q := range primes {
			if i*q > d {
				break
			}
			sample[i*q] = sample[i] * sample[q] % p
			if i%q == 0 {
				break
			}
		}
	}

	prefix[0] = 1
	for i := int64(1); i <= d; i++ {
		running = (running + sample[i]) % p
		sample[i] = (sample[i-1] + running) % p
		prefix[i] = prefix[i-1] * (x - i + 1) % p
		fact = fact * i % p
	}
	invfact[d] = power(fact, p-2, p)
	for i := d; i > 0; i-- {
		invfact[i-1] = invfact[i] * i % p
	}
	// The denominator at node i is (-1)^(d-i) i! (d-i)!.
	var suffix, result int64 = 1, 0
	for i := d; i >= 0; i-- {
		term := sample[i] * prefix[i] % p * suffix % p * invfact[i] % p * invfact[d-i] % p
		if (d-i)%2 == 0 {
			result += term
		} else {
			result -= term
		}
		suffix = suffix * (x - i) % p
	}
	return (result%p + p) % p
}
func main() {
	var total int64
	for p := int64(2000000001); p < 2000002000; p += 2 {
		j := int64(3)
		for j*j <= p && p%j != 0 {
			j += 2
		}
		if j*j > p {
			total += evaluate(10000, 1000000000000, p)
		}
	}
	fmt.Println(total)
}
