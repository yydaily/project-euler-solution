## The Gathering

Place $m\ge2$ balls independently and uniformly in $n\ge2$ bowls arranged in a circle. At each step choose a random ball and move it one bowl clockwise or anticlockwise with equal probability. Stop once all balls occupy one bowl, possibly at time zero.

Let $F(n,m)$ denote the expected number of moves. In particular $F(2,2)=1/2$, $F(3,2)=4/3$, $F(2,3)=9/4$ and $F(4,5)=6875/24$. Set $G(N,M)=\sum_{n=2}^N\sum_{m=2}^M F(n,m)$. Given $G(3,3)=137/12$, $G(4,5)=6277/12$ and $G(6,6)\approx1.681521567954\cdot10^4$, compute $G(12,12)$ in scientific notation with twelve places after the decimal point.

[Project Euler #930](https://projecteuler.net/problem=930)
