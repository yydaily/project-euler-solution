package main

import (
	"fmt"
	"sort"
)

type paths struct{ count, inside int64 }

func inverse(a, n int64) int64 {
	x, y, b := int64(1), int64(0), n
	for b > 0 {
		q := a / b
		a, b = b, a-q*b
		x, y = y, x-q*y
	}
	if a != 1 {
		return 0
	}
	return (x + n) % n
}

func solve(n int64) int64 {
	allowed, composite := make([]bool, n+1), make([]bool, n+1)
	allowed[1], allowed[2] = true, true
	for p := int64(3); p <= n; p += 2 {
		if composite[p] {
			continue
		}
		for j := p * p; j <= n; j += 2 * p {
			composite[j] = true
		}
		if p%4 != 1 {
			continue
		}
		for v := p; v <= n; v *= p {
			allowed[v] = true
			if 2*v <= n {
				allowed[2*v] = true
			}
		}
	}
	triangles := make(map[int64][2]int64)
	for u := int64(1); u*u <= n; u++ {
		for w := int64(1); w < u && u*u+w*w <= n; w++ {
			v := u*u + w*w
			if !allowed[v] {
				continue
			}
			r := w * inverse(u, v) % v
			if r == 0 {
				continue
			}
			if r > v-r {
				r = v - r
			}
			a, b := (r*r+1)/v, ((v-r)*(v-r)+1)/v
			if allowed[a] && allowed[b] {
				triangles[v] = [2]int64{a, b}
			}
		}
	}
	edges := make(map[int64]paths)
	get := func(key int64) paths {
		if p, ok := edges[key]; ok {
			return p
		}
		return paths{1, 0}
	}
	vertices := make([]int64, 0, len(triangles))
	for v := range triangles {
		vertices = append(vertices, v)
	}
	sort.Slice(vertices, func(i, j int) bool { return vertices[i] > vertices[j] })
	var total int64
	for _, v := range vertices {
		pair := triangles[v]
		a, b := pair[0], pair[1]
		x, y, z := get(a*n+v), get(b*n+v), get(a*n+b)
		count := x.count * y.count
		inside := x.count*y.inside + y.count*x.inside + v*count
		total += z.count*inside + count*(z.inside+(a+b)*z.count)
		edges[a*n+b] = paths{z.count + count, z.inside + inside}
	}
	return total
}

func main() {
	fmt.Println(solve(1000000))
}
