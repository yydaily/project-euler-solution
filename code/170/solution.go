package main

import "fmt"

func extend(mask, value int) int {
	for {
		bit := 1 << (value % 10)
		if mask&bit != 0 {
			return -1
		}
		mask |= bit
		value /= 10
		if value == 0 {
			return mask
		}
	}
}

func finish(text []byte, factor, mask int) bool {
	if len(text) == 0 {
		return mask == 1023
	}
	product := 0
	for i, c := range text {
		if i > 0 && text[0] == '0' {
			break
		}
		product = product*10 + int(c-'0')
		if product%factor != 0 {
			continue
		}
		updated := extend(mask, product/factor)
		if updated >= 0 && finish(text[i+1:], factor, updated) {
			return true
		}
	}
	return false
}

func valid(text []byte) bool {
	first := 0
	for cut := 1; cut < 10; cut++ {
		// The first two inputs use at most nine digits and cannot both start with 9.
		if cut == 9 && text[0] == '9' {
			break
		}
		first = first*10 + int(text[cut-1]-'0')
		if first%3 != 0 {
			continue
		}
		// The common factor divides every product, hence their concatenation.
		rest := 0
		for _, c := range text[cut:] {
			rest = rest*10 + int(c-'0')
		}
		common := first
		for rest != 0 {
			common, rest = rest, common%rest
		}
		for d := 1; d*d <= common; d++ {
			if common%d != 0 {
				continue
			}
			for _, factor := range []int{d, common / d} {
				if factor%3 != 0 {
					continue
				}
				mask := extend(extend(0, factor), first/factor)
				if mask >= 0 && finish(text[cut:], factor, mask) {
					return true
				}
			}
		}
	}
	return false
}

func search(text []byte, used int) bool {
	if len(text) == 10 {
		if !valid(text) {
			return false
		}
		fmt.Println(string(text))
		return true
	}
	for digit := 9; digit >= 0; digit-- {
		if used&(1<<digit) != 0 || (used == 0 && digit == 0) {
			continue
		}
		if search(append(text, byte('0'+digit)), used|(1<<digit)) {
			return true
		}
	}
	return false
}

func main() { search(make([]byte, 0, 10), 0) }
