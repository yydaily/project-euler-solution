package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func allowed(c int) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' ||
		'0' <= c && c <= '9' || strings.IndexByte(" ,.()[]?!;:-+*/'\"", byte(c)) >= 0
}

// Each column uses one key letter. Require a unique match for this text.
func columnSum(counts *[128]int) (int, bool) {
	result := -1
	for key := int('a'); key <= 'z'; key++ {
		sum, valid := 0, true
		for code, count := range counts {
			if count == 0 {
				continue
			}
			plain := code ^ key
			if !allowed(plain) {
				valid = false
				break
			}
			sum += count * plain
		}
		if valid {
			if result != -1 {
				return 0, false
			}
			result = sum
		}
	}
	return result, result != -1
}

func main() {
	data, err := os.ReadFile("in")
	if os.IsNotExist(err) {
		data, err = os.ReadFile("code/59/in")
	}
	if err != nil {
		log.Fatal(err)
	}

	var columns [3][128]int
	for i, token := range strings.Fields(strings.ReplaceAll(string(data), ",", " ")) {
		code, err := strconv.Atoi(token)
		if err != nil || code < 0 || code >= 128 {
			log.Fatal("Invalid ASCII code")
		}
		columns[i%3][code]++
	}

	total := 0
	for i := range columns {
		sum, ok := columnSum(&columns[i])
		if !ok {
			log.Fatal("Expected one matching key letter per column")
		}
		total += sum
	}
	fmt.Println(total)
}
