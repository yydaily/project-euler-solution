package main

import "fmt"

func isPalindrome(value int) bool {
	reversed := 0
	for n := value; n > 0; n /= 10 {
		reversed = reversed*10 + n%10
	}
	return reversed == value
}

func main() {
	const limit = 100_000_000
	palindromes := make(map[int]bool)
	for i := 1; i*i+(i+1)*(i+1) < limit; i++ {
		sum := i * i
		for j := i + 1; ; j++ {
			sum += j * j
			if sum >= limit {
				break
			}
			// Every eight-digit palindrome is divisible by 11.
			if sum >= 10_000_000 && sum < 100_000_000 && sum%11 != 0 {
				continue
			}
			if isPalindrome(sum) {
				palindromes[sum] = true
			}
		}
	}
	var total int64
	for value := range palindromes {
		total += int64(value)
	}
	fmt.Println(total)
}
