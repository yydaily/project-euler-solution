## Triangular Pizza

Choose a point $P$ strictly inside a triangular pizza. Make $n$ straight cuts from it to the boundary so that the resulting $n$ pieces are all triangles of equal area. Let $\psi(n)$ count the distinct ways to do this. For $n=3$ there are seven possibilities.

![Seven equal-area cuts](0747_PizzaDiag.jpg)

Given $\psi(6)=34$, $\psi(10)=90$, define $\Psi(m)=\sum_{n=3}^m\psi(n)$. We have $\Psi(10)=345$ and $\Psi(1000)=172166601$. Find $\Psi(10^8)$ modulo $1000000007$.

[Project Euler #747](https://projecteuler.net/problem=747)
