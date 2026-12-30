package main

import "fmt"

var best int64 = 100000001
var primes []int64

func possible(a, b int64) bool {
	if a <= 2 {
		return true
	}
	slack := 1 - a%2
	blocks := (b + slack) / (a - 1)
	return b <= blocks*(a+1)+slack
}

func enoughRooms(size int64, tau int) bool {
	// Every divisor a with a^3 <= 2*size gives a tileable room.
	spare := (tau+1)/2 - 200
	for a := int64(1); a*a*a <= 2*size; a++ {
		if size%a == 0 {
			spare--
			if spare < 0 {
				return false
			}
		}
	}
	return true
}

func freeRooms(size int64) int {
	rooms := 0
	for a := int64(3); a*a <= size; a++ {
		if size%a == 0 && !possible(a, size/a) {
			rooms++
		}
	}
	return rooms
}

func search(start int, size int64, tau int) {
	if tau >= 399 && enoughRooms(size, tau) && freeRooms(size) == 200 {
		best = size
		return
	}
	// Each extra prime factor can at most double the divisor count.
	for i := start; i < len(primes); i++ {
		p := primes[i]
		lower := size * p
		for t := 2 * tau; t < 399 && lower < best; t *= 2 {
			lower *= p
		}
		if lower >= best {
			break
		}
		value := size * p
		for e := 1; value < best; e, value = e+1, value*p {
			search(i+1, value, tau*(e+1))
		}
		if start == 0 {
			break
		} // Only even areas.
	}
}

func main() {
	for p := int64(2); p <= 10000; p++ {
		prime := true
		for q := int64(2); q*q <= p; q++ {
			if p%q == 0 {
				prime = false
				break
			}
		}
		if prime {
			primes = append(primes, p)
		}
	}
	search(0, 1, 1)
	fmt.Println(best)
}
