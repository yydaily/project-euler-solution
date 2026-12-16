package main

import (
	"bufio"
	"fmt"
	"os"
)

var values = [256]int{'I': 1, 'V': 5, 'X': 10, 'L': 50, 'C': 100, 'D': 500, 'M': 1000}
var lengths = [...]int{0, 1, 2, 3, 2, 1, 2, 3, 4, 2}

func savings(roman string) int {
	number, right := 0, 0
	for i := len(roman) - 1; i >= 0; i-- {
		value := values[roman[i]]
		if value < right {
			number -= value
		} else {
			number += value
		}
		right = value
	}
	shortest := number / 1000
	for place := 1; place <= 100; place *= 10 {
		shortest += lengths[number/place%10]
	}
	return len(roman) - shortest
}

func main() {
	file, err := os.Open("in")
	if err != nil {
		file, err = os.Open("code/89/in")
	}
	if err != nil {
		panic(err)
	}
	defer file.Close()

	input := bufio.NewScanner(file)
	input.Split(bufio.ScanWords)
	total := 0
	for input.Scan() {
		total += savings(input.Text())
	}
	if err := input.Err(); err != nil {
		panic(err)
	}
	fmt.Println(total)
}
