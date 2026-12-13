package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	input, err := os.Open("in")
	if os.IsNotExist(err) {
		input, err = os.Open("code/18/in")
	}
	if err != nil {
		log.Fatal(err)
	}
	defer input.Close()

	scanner := bufio.NewScanner(input)
	scanner.Split(bufio.ScanWords)
	nextInt := func() int {
		if !scanner.Scan() {
			log.Fatal("incomplete triangle")
		}
		value, err := strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatal(err)
		}
		return value
	}

	rows := nextInt()
	if rows <= 0 {
		log.Fatal("expected a positive row count")
	}
	triangle := make([][]int, rows)
	for row := range triangle {
		triangle[row] = make([]int, row+1)
		for col := range triangle[row] {
			triangle[row][col] = nextInt()
		}
	}

	// Each entry becomes the best path sum from that position to the bottom.
	for row := rows - 2; row >= 0; row-- {
		below := triangle[row+1]
		for col := range triangle[row] {
			triangle[row][col] += max(below[col], below[col+1])
		}
	}
	fmt.Println(triangle[0][0])
}
