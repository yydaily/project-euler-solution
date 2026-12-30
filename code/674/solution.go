package main

import (
	"fmt"
	"os"
	"strings"
)

const mod int64 = 1000000000

type node struct {
	left, right, parent *node
	linked, visited     int
	value               int64
}

var epoch int
var variables = map[string]*node{}

type parser struct {
	line string
	pos  int
}

func (p *parser) term() *node {
	if p.line[p.pos] == 'I' {
		p.pos += 2
		a := p.term()
		p.pos++
		b := p.term()
		p.pos++
		return &node{left: a, right: b}
	}
	start := p.pos
	for p.pos < len(p.line) && p.line[p.pos] >= 'a' && p.line[p.pos] <= 'z' {
		p.pos++
	}
	name := p.line[start:p.pos]
	if variables[name] == nil {
		variables[name] = &node{}
	}
	return variables[name]
}
func root(p *node) *node {
	for p.linked == epoch {
		if p.parent.linked == epoch {
			p.parent = p.parent.parent
		}
		p = p.parent
	}
	return p
}
func unify(a, b *node) {
	a, b = root(a), root(b)
	if a == b {
		return
	}
	if a.left == nil {
		a, b = b, a
	}
	b.linked, b.parent = epoch, a
	if b.left != nil {
		unify(a.left, b.left)
		unify(a.right, b.right)
	}
}
func evaluate(p *node) int64 {
	p = root(p)
	if p.left == nil {
		return 0
	}
	if p.visited == epoch {
		return p.value
	}
	p.visited, p.value = epoch, -1
	x := evaluate(p.left)
	if x < 0 {
		return -1
	}
	y := evaluate(p.right)
	if y < 0 {
		return -1
	}
	s := 1 + x + y
	p.value = (s*s + y - x) % mod
	return p.value
}
func solve() int64 {
	data, err := os.ReadFile("0674_i_expressions.txt")
	if err != nil {
		panic(err)
	}
	var roots []*node
	var total int64
	for _, line := range strings.Fields(string(data)) {
		p := parser{line: line}
		a := p.term()
		for _, b := range roots {
			epoch++
			unify(a, b)
			if v := evaluate(a); v > 0 {
				total += v
			}
		}
		roots = append(roots, a)
	}
	return total % mod
}
func main() { fmt.Printf("%09d\n", solve()) }
