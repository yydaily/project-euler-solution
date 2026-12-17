package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strings"
)

func main() {
	input, err := os.Open("in")
	if err != nil {
		input, err = os.Open("code/99/in")
	}
	if err != nil {
		panic(err)
	}
	defer input.Close()

	best := -1.0
	line, answer := 0, 0
	rows := bufio.NewScanner(input)
	for rows.Scan() {
		line++
		var base, exponent float64
		row := strings.ReplaceAll(rows.Text(), ",", " ")
		if _, err := fmt.Sscan(row, &base, &exponent); err != nil {
			panic(err)
		}
		score := exponent * math.Log(base)
		if score > best {
			best, answer = score, line
		}
	}
	if err := rows.Err(); err != nil {
		panic(err)
	}
	fmt.Println(answer)
}
