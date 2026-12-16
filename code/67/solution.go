package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func nextInt(input *bufio.Scanner) int {
	if !input.Scan() {
		panic("missing triangle value")
	}
	value, err := strconv.Atoi(input.Text())
	if err != nil {
		panic(err)
	}
	return value
}

func main() {
	file, err := os.Open("in")
	if err != nil {
		file, err = os.Open("code/67/in")
	}
	if err != nil {
		panic(err)
	}
	defer file.Close()
	input := bufio.NewScanner(file)
	input.Split(bufio.ScanWords)
	rows := nextInt(input)
	best := make([]int, rows)
	for row := 0; row < rows; row++ {
		left := 0
		for col := 0; col <= row; col++ {
			value := nextInt(input)
			// Save the previous row's entry before overwriting it.
			above := best[col]
			parent := above
			if col > 0 && (col == row || left > above) {
				parent = left
			}
			best[col] = parent + value
			left = above
		}
	}
	answer := best[0]
	for _, v := range best[1:] {
		if v > answer {
			answer = v
		}
	}
	fmt.Println(answer)
}
