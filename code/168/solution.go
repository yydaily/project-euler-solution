package main

import "fmt"

func main() {
	total := 0
	for k := 1; k <= 9; k++ {
		divisor := 10*k - 1
		modulus := 100000 * divisor
		power := 10
		for length := 2; length <= 100; length++ {
			power = power * 10 % modulus
			for digit := k; digit <= 9; digit++ {
				// Keep enough precision to divide exactly before taking five digits.
				numerator := digit * (power - 1) % modulus
				if numerator%divisor == 0 {
					total += numerator / divisor
				}
			}
		}
	}
	fmt.Printf("%05d\n", total%100000)
}
