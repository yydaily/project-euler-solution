package main

import (
	"fmt"
	"math/big"
	"strconv"
)

func solve() string {
	const limit = 50000
	var mask [1 << 11]int64
	var tail [limit]int64
	var seen [limit]int
	var minLength [limit + 1]int
	for i := 1; i < len(mask); i++ {
		mask[i] = 10*mask[i/2] + int64(i%2)
	}
	var sum, term big.Int
	stamp, digitsN, scale := 0, 1, int64(10)
	for n := int64(1); n <= limit; n++ {
		if n == scale {
			digitsN++
			scale *= 10
		}
		if minLength[n] < 0 {
			continue
		}
		for length := max(digitsN, minLength[n]); ; length++ {
			if length > 22 {
				panic("Increase digit bound")
			}
			k := length / 2
			h := length - k
			width := 9*mask[(1<<k)-1] + 1
			shift := width % n
			const bound int64 = 100_000_000_000
			best, last := bound, int64(0)
			for a := int64(0); a < 9; a++ {
				if a*mask[(1<<h)-1] > best {
					break
				}
				for b := a + 1; b <= 9; b++ {
					if n%2 == 0 && a%2 != 0 && b%2 != 0 {
						continue
					}
					if n%5 == 0 && a%5 != 0 && b%5 != 0 {
						continue
					}
					if n%10 == 0 && a != 0 {
						continue
					}
					stamp++
					// Descending suffixes leave the least one for each residue.
					for j := (1 << k) - 1; j >= 0; j-- {
						y := a*mask[(1<<k)-1] + (b-a)*mask[j]
						seen[y%n], tail[y%n] = stamp, y
					}
					first := 0
					if a == 0 {
						first = 1 << (h - 1)
					}
					for i := first; i < 1<<h; i++ {
						x := a*mask[(1<<h)-1] + (b-a)*mask[i]
						if x > best {
							break
						}
						r := (n - x*shift%n) % n
						if seen[r] == stamp {
							if x < best || tail[r] < last {
								best, last = x, tail[r]
							}
							break
						}
					}
				}
			}
			if best < bound {
				term.Mul(big.NewInt(best), big.NewInt(width))
				term.Add(&term, big.NewInt(last))
				// A divisible multiple shares this exact minimum. Mark it done.
				for m := n; m <= limit; m += n {
					if minLength[m] < 0 {
						continue
					}
					if (best*(width%m)+last)%m != 0 {
						minLength[m] = max(minLength[m], length)
						continue
					}
					minLength[m] = -1
					sum.Add(&sum, &term)
				}
				break
			}
		}
	}
	digits := sum.String()
	v, _ := strconv.ParseInt(digits[:14], 10, 64)
	s := strconv.FormatInt((v+5)/10, 10)
	return fmt.Sprintf("%s.%se%d", s[:1], s[1:], len(digits)-1)
}
func main() { fmt.Println(solve()) }
