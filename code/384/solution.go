package main

import "fmt"

type state struct {
	level  int
	second bool
	target int64
}

var memo = make(map[state]int64)

func count(level int, second bool, target int64) int64 {
	// A(m+1) = A(m) B(m), B(m+1) = A(m) -B(m).
	if level == 0 {
		if target == 1 {
			return 1
		}
		return 0
	}
	shift := int64(1) << (level / 2)
	if target > 4*shift || target < -4*shift {
		return 0
	}
	key := state{level, second, target}
	if v, ok := memo[key]; ok {
		return v
	}
	right := target - shift
	if second {
		right = -right
	}
	memo[key] = count(level-1, false, target) + count(level-1, true, right)
	return memo[key]
}

func locate(target, rank int64) int64 {
	level := 0
	for count(level, false, target) < rank {
		level++
	}
	var index int64
	second := false
	for ; level > 0; level-- {
		left := count(level-1, false, target)
		if rank <= left {
			second = false
		} else {
			rank -= left
			index += 1 << (level - 1)
			target -= 1 << (level / 2)
			if second {
				target = -target
			}
			second = true
		}
	}
	return index
}

func main() {
	var total, a, b int64 = 0, 1, 1
	for i := 2; i <= 45; i++ {
		a, b = b, a+b
		total += locate(b, a)
	}
	fmt.Println(total)
}
