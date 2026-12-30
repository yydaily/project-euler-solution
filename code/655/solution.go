package main

import "fmt"

const modulus int = 10000019

func enumerateDigits(weights []int, r int, count []int32) {
	if len(weights) == 0 {
		count[r]++
		return
	}
	for d := 0; d < 10; d++ {
		enumerateDigits(weights[1:], r, count)
		r += weights[0]
		if r >= modulus {
			r -= modulus
		}
	}
}

func histogram(weights []int) []int32 {
	split := min(7, len(weights))
	count := make([]int32, modulus)
	enumerateDigits(weights[:split], 0, count)
	for _, w := range weights[split:] {
		next := make([]int32, modulus)
		copy(next, count)
		shift := 0
		for d := 1; d < 10; d++ {
			shift = (shift + w) % modulus
			// Split the cyclic shift into two sequential reads.
			for r := 0; r < shift; r++ {
				next[r] += count[r+modulus-shift]
			}
			for r := shift; r < modulus; r++ {
				next[r] += count[r-shift]
			}
		}
		count = next
	}
	return count
}

func divisible(length int) int64 {
	ten := make([]int, length)
	ten[0] = 1
	for i := 1; i < length; i++ {
		ten[i] = ten[i-1] * 10 % modulus
	}
	weights := make([]int, (length+1)/2)
	mid := len(weights) / 2
	for i := range weights {
		j := length - 1 - i
		w := ten[i]
		if i != j {
			w = (w + ten[j]) % modulus
		}
		if i >= mid {
			w = (modulus - w) % modulus
		}
		weights[i] = w
	}
	left := histogram(weights[:mid])
	right := histogram(weights[mid:])
	var total int64
	for r, v := range left {
		total += int64(v) * int64(right[r])
	}
	return total
}

func main() {
	// 不足位数的同奇偶回文可以在两端补零，除去两次计入的全零串。
	fmt.Println(divisible(31) + divisible(32) - 2)
}
