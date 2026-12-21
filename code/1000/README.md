## Problem $1000$

Compute three starting values at $N=1000$.

* $I(N)$ is the largest sum of bitwise ANDs across a bipartition of $1,\ldots,N$, counting each cross pair once. For $N=10$, the set $\{1,4,7,10\}$ and its complement give the optimum 50.
* $X(N)$ is the maximum sum of strictly increasing consecutive edge weights in a finite sequence of values from 1 to $N$, allowing repetitions. The weight from $x$ to $y$ is the bitwise XOR of their squares. The sequence $2,1,3,2,4,3$ yields $X(4)=71$, and $X(10)=702$.
* $C(N)$ counts ordered three-pile Nim positions with each pile in $[0,N)$ that can occur only as starting positions. A player must make a winning move whenever possible and otherwise may make any legal move. For example, $(1,1,1)$ is unreachable and $C(10)=123$.

Start $M$ at indices $0,1,2$ with $I(1000),X(1000),C(1000)$ respectively. Each subsequent term is the product of the previous three. Given $M(4)\equiv457587170\pmod{10^9+7}$, find $M(1000)$ modulo $10^9+7$.

[Project Euler #1000](https://projecteuler.net/problem=1000)
