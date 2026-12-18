package main

import "fmt"

func winning(limit int) int {
	const start = 64
	const size = 4*start + 2
	var grundy [size]int
	var seen [2 * size]int
	for n := 2; n < size; n++ {
		for i := 0; i < n/2; i++ {
			seen[grundy[i]^grundy[n-2-i]] = n
		}
		for seen[grundy[n]] == n {
			grundy[n]++
		}
	}
	// This finite check implies periodicity for all larger n by induction.
	for period := 1; period <= start; period++ {
		valid := true
		for i := start; i < 2*start+period+2; i++ {
			if grundy[i] != grundy[i+period] {
				valid = false
				break
			}
		}
		if !valid {
			continue
		}
		result := 0
		for i := 1; i < start && i <= limit; i++ {
			if grundy[i] != 0 {
				result++
			}
		}
		for i := start; i < start+period && i <= limit; i++ {
			if grundy[i] != 0 {
				result += 1 + (limit-i)/period
			}
		}
		return result
	}
	panic("No verified period")
}

func main() { fmt.Println(winning(1000000)) }
