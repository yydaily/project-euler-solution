## Row-major vs Column-major

An $n\times m$ matrix contains the integers from one through $nm$. Let $S(n,m)$ be the minimum number of pairwise swaps needed to change row-major filling to column-major filling. For $3\times4$ the first row changes from $1,2,3,4$ to $1,4,7,10$ and the minimum is eight swaps.

Given $\sum_{2\le n\le m\le100}S(n,m)=12578833$, find $\sum_{2\le n\le m\le100}S(n^4,m^4)$.

[Project Euler #913](https://projecteuler.net/problem=913)
