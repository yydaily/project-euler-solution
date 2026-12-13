package main

import "fmt"

func isSunday(y, m, d int) bool {
	// Zeller's congruence treats January and February as months 13 and 14 of the previous year.
	if m <= 2 {
		m += 12
		y--
	}
	return (d+1+2*m+3*(m+1)/5+y+y/4-y/100+y/400)%7 == 0
}

func main() {
	sundays := 0
	for year := 1901; year <= 2000; year++ {
		for month := 1; month <= 12; month++ {
			if isSunday(year, month, 1) {
				sundays++
			}
		}
	}
	fmt.Println(sundays)
}
