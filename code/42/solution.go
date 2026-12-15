package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"math"
	"os"
)

func isTriangle(value int) bool {
	// If value = n(n+1)/2, then 8*value + 1 = (2n+1)^2.
	square := 8*value + 1
	root := int(math.Sqrt(float64(square)))
	return root*root == square
}

func main() {
	file, err := os.Open("in")
	if os.IsNotExist(err) {
		file, err = os.Open("code/42/in")
	}
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	// Both the local list and the quoted CSV contain runs of uppercase letters.
	input := bufio.NewReader(file)
	count, value := 0, 0
	for {
		letter, err := input.ReadByte()
		if err != nil && err != io.EOF {
			log.Fatal(err)
		}
		if letter >= 'A' && letter <= 'Z' {
			value += int(letter - 'A' + 1)
			continue
		}
		if value > 0 && isTriangle(value) {
			count++
		}
		value = 0
		if err == io.EOF {
			break
		}
	}
	fmt.Println(count)
}
