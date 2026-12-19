## Proportionate Nim

Two players alternate on two heaps. For a positive integer $n$, remove $n$ stones from one heap, $n$ from both, or $n$ from one and $2n$ from the other. The last player to move wins. Positions are unordered. For instance $(2,6)$ can reach $(0,2),(0,4),(0,5),(0,6),(1,2),(1,4),(1,5),(1,6),(2,2),(2,3),(2,4),(2,5)$.

A position is losing when the player to move cannot force a win. Let $f(M)$ sum $x+y$ for losing positions $x\le y$, $x+y\le M$. For $M=10$ the nonzero ones are $(1,3),(2,6),(4,5)$, so $f(10)=21$. Given $f(100)=1164$ and $f(1000)=117002$, find $f(10^7)$.

[Project Euler #665](https://projecteuler.net/problem=665)
