## Divisor Game

Two players take turns. A position contains $k$ piles of stones. A move replaces one pile by two piles, each of whose sizes must divide the original size and be strictly between $1$ and the original size. The first player unable to move loses.

Let $f(n,k)$ count winning starting positions for the first player under perfect play, with each of the $k$ pile sizes between $2$ and $n$ inclusive. Given $f(10,5)=40085$, find $f(10^7,10^{12})$ modulo $987654321$.

[Project Euler #550](https://projecteuler.net/problem=550)
