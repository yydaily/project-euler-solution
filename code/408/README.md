## Admissible Paths Through a Grid

Call a lattice point $(x,y)$ forbidden when $x$, $y$ and $x+y$ are all positive perfect squares. For instance $(9,16)$ is forbidden, whereas $(0,4)$, $(3,1)$ and $(9,4)$ are allowed.

A path uses unit steps north and east. It is admissible if all intermediate points are allowed. Let $P(n)$ count admissible paths from $(0,0)$ to $(n,n)$. Given $P(5)=252$, $P(16)=596994440$ and $P(1000)\bmod1000000007=341920854$, find $P(10^7)$ modulo $1000000007$.

[Project Euler #408](https://projecteuler.net/problem=408)
