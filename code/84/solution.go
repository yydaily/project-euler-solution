package main

import (
	"fmt"
	"math/rand"
	"sort"
)

const (
	stay    = -1
	railway = -2
	utility = -3
	back    = -4
)

func main() {
	rng := rand.New(rand.NewSource(84))
	nextRailway := [40]int{7: 15, 22: 25, 36: 5}
	var visits [40]int
	for game := 0; game < 128; game++ {
		chest := [16]int{0, 10, stay, stay, stay, stay, stay, stay,
			stay, stay, stay, stay, stay, stay, stay, stay}
		chance := [16]int{0, 10, 11, 24, 39, 5, railway, railway, utility, back,
			stay, stay, stay, stay, stay, stay}
		rng.Shuffle(len(chest), func(i, j int) { chest[i], chest[j] = chest[j], chest[i] })
		rng.Shuffle(len(chance), func(i, j int) { chance[i], chance[j] = chance[j], chance[i] })
		pos, doubles, cc, ch := 0, 0, 0, 0
		// Eight independent pairs of four-sided dice fit in one 32-bit draw.
		var bits uint32
		for roll := 0; roll < 100_000; roll++ {
			if roll%8 == 0 {
				bits = rng.Uint32()
			}
			a, b := int(bits&3)+1, int((bits>>2)&3)+1
			bits >>= 4
			if a == b {
				doubles++
			} else {
				doubles = 0
			}
			pos = (pos + a + b) % 40
			if doubles == 3 || pos == 30 {
				pos, doubles = 10, 0
			}
			if pos == 7 || pos == 22 || pos == 36 {
				card := chance[ch]
				ch = (ch + 1) % 16
				switch card {
				case railway:
					pos = nextRailway[pos]
				case utility:
					if pos == 22 {
						pos = 28
					} else {
						pos = 12
					}
				case back:
					pos -= 3
				case stay:
				default:
					pos = card
					if pos == 10 {
						doubles = 0
					}
				}
			}
			// CH3 can send us back three squares to CC3.
			if pos == 2 || pos == 17 || pos == 33 {
				card := chest[cc]
				cc = (cc + 1) % 16
				if card != stay {
					pos = card
					if pos == 10 {
						doubles = 0
					}
				}
			}
			visits[pos]++
		}
	}
	order := make([]int, len(visits))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(i, j int) bool { return visits[order[i]] > visits[order[j]] })
	fmt.Printf("%02d%02d%02d\n", order[0], order[1], order[2])
}
