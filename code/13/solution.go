package main

import (
	"bufio"
	"fmt"
	"log"
	"math/big"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	var total, number big.Int
	for i := 0; i < 100; i++ {
		if _, err := fmt.Fscan(reader, &number); err != nil {
			log.Fatal(err)
		}
		total.Add(&total, &number)
	}
	fmt.Println(total.String()[:10])
}
