package main

import (
	"fmt"
	"math"
)

type corner struct {
	gain, loss, saving float64
	width, height      int
}

func bestCorner(ratio float64, side int) corner {
	limit := int(2 * ratio)
	if limit > side {
		limit = side
	}
	dp := make([]corner, limit+1)
	var best corner
	for y := 1; y <= limit; y++ {
		for z := 0; z < y; z++ {
			dy := float64(y - z)
			mean := float64(y+z) / 2
			slope := ratio - mean
			if slope <= 0 {
				break
			}
			// The gain is concave in dx. Test both adjacent integers.
			x := int(dy * slope / math.Sqrt(mean*(2*ratio-mean)))
			for dx := x; dx <= x+1; dx++ {
				saved := float64(dx) + dy - math.Hypot(float64(dx), dy)
				loss := mean * float64(dx)
				gain := dp[z].gain + ratio*saved - loss
				if gain > dp[y].gain {
					dp[y] = corner{gain, dp[z].loss + loss, dp[z].saving + saved, dp[z].width + dx, y}
				}
			}
		}
		if dp[y].gain > best.gain {
			best = dp[y]
		}
	}
	return best
}

func solve(side int) float64 {
	ratio := float64(side) / 4
	for {
		c := bestCorner(ratio, side)
		if 2*c.width > side || 2*c.height > side {
			panic("overlapping corners")
		}
		updated := (float64(side*side) - 4*c.loss) / (4 * (float64(side) - c.saving))
		if math.Abs(updated-ratio) < 1e-12 {
			return updated
		}
		ratio = updated
	}
}

func main() { fmt.Printf("%.8f\n", solve(500)) }
