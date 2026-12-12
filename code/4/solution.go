package main

import "fmt"

func main() {
	// 143 * 707 = 101101, so the largest palindrome has six digits.
	for half := 999; half >= 100; half-- {
		palindrome := half
		for n := half; n > 0; n /= 10 {
			palindrome = palindrome*10 + n%10
		}

		// Every even-length palindrome is divisible by 11.
		// One factor must be a multiple of 11, and the other is at most 999.
		for factor := 990; factor*999 >= palindrome; factor -= 11 {
			if palindrome%factor == 0 {
				fmt.Println(palindrome)
				return
			}
		}
	}
}
