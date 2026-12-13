package main

import "fmt"

var belowTwenty = [...]string{
	"", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine",
	"ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen",
}
var tens = [...]string{"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety"}

func letterCount(n int) int {
	if n == 1000 {
		return len("one") + len("thousand")
	}

	count := 0
	if n >= 100 {
		count = len(belowTwenty[n/100]) + len("hundred")
		n %= 100
		if n != 0 {
			count += len("and")
		}
	}

	if n < 20 {
		return count + len(belowTwenty[n])
	}
	return count + len(tens[n/10]) + len(belowTwenty[n%10])
}

func main() {
	total := 0
	for n := 1; n <= 1000; n++ {
		total += letterCount(n)
	}
	fmt.Println(total)
}
