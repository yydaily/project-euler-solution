package main

import "fmt"

const limit = 200

func search(chain []int, target, remaining int) bool {
	last := chain[len(chain)-1]
	if last == target {
		return true
	}
	if remaining == 0 {
		return false
	}

	// After this step only remaining - 1 doublings are possible.
	factor := 1 << (remaining - 1)
	lower := max(last+1, (target+factor-1)/factor)
	var seen [limit + 1]bool
	if remaining == 2 {
		for _, v := range chain {
			seen[v] = true
		}
	}
	for i := len(chain) - 1; i >= 0 && 2*chain[i] >= lower; i-- {
		for j := i; j >= 0; j-- {
			value := chain[i] + chain[j]
			if value < lower {
				break
			}
			if value > target || seen[value] {
				continue
			}
			seen[value] = true
			if value == target {
				return true
			}
			if remaining == 2 {
				// The final sum must use value, or it was already a one-step candidate.
				if 2*value == target || (target-value <= last && seen[target-value]) {
					return true
				}
				continue
			}
			if search(append(chain, value), target, remaining-1) {
				return true
			}
		}
	}
	return false
}

func minimumSteps(target int) int {
	steps := 0
	for 1<<steps < target {
		steps++
	}
	chain := make([]int, 1, target)
	chain[0] = 1
	for !search(chain, target, steps) {
		steps++
	}
	return steps
}

func main() {
	total := 0
	for k := 1; k <= limit; k++ {
		total += minimumSteps(k)
	}
	fmt.Println(total)
}
