package main

import (
	"fmt"
	"strings"
)

func roman(n int) string {
	symbols, text := "IVXLCDM", ""
	place := 100
	for i := 4; i >= 0; i -= 2 {
		digit := n / place % 10
		one, five := symbols[i:i+1], symbols[i+1:i+2]
		switch digit {
		case 4:
			text += one + five
		case 9:
			text += one + symbols[i+2:i+3]
		default:
			if digit >= 5 {
				text += five
			}
			text += strings.Repeat(one, digit%5)
		}
		place /= 10
	}
	return text
}

func solve() float64 {
	expect := make(map[string]float64)
	for n := 999; n >= 0; n-- {
		s := roman(n)
		sum, weight := float64(n), 1.0
		for _, c := range "IVXLCDM" {
			if value, ok := expect[s+string(c)]; ok {
				sum += 7 * value
				weight += 7
			}
		}
		expect[s] = sum / weight
	}
	return expect[""] + 7000.0/43
}
func main() { fmt.Printf("%.8f\n", solve()) }
