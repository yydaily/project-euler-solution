package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	data, err := os.ReadFile("keylog.txt")
	if err != nil {
		data, err = os.ReadFile("code/79/keylog.txt")
	}
	if err != nil {
		panic(err)
	}
	before := make(map[byte]map[byte]bool)
	for _, triple := range strings.Fields(string(data)) {
		if len(triple) != 3 {
			panic("expected three digits")
		}
		for i := 0; i < 3; i++ {
			digit := triple[i]
			if before[digit] == nil {
				before[digit] = make(map[byte]bool)
			}
			if i > 0 {
				before[digit][triple[i-1]] = true
			}
		}
	}

	var order []byte
	for len(before) > 0 {
		var ready []byte
		for digit, parents := range before {
			if len(parents) == 0 {
				ready = append(ready, digit)
			}
		}
		if len(ready) != 1 {
			panic("expected a unique topological order")
		}
		digit := ready[0]
		order = append(order, digit)
		delete(before, digit)
		for _, parents := range before {
			delete(parents, digit)
		}
	}
	fmt.Println(string(order))
}
