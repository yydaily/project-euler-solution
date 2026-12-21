## Permutation Powers

Rank permutations of $1,\ldots,n$ lexicographically by their one-line forms, starting at one. For example $(2,1,3)$ has rank three. Write $\pi^k$ for $k$ applications of $\pi$.

Set $n=m(m+1)/2$. Split the integers into consecutive blocks of lengths $1,2,\ldots,m$. The permutation $\sigma$ advances one step cyclically within each block. Define $\tau(i)=((10^9+7)i\bmod n)+1$ and $\pi=\tau^{-1}\circ\sigma\circ\tau$.

Let $P(m)=\sum_{k=1}^{m!}\operatorname{rank}(\pi^k)$. Given $P(2)=4$, $P(3)=780$ and $P(4)=38810300$, compute $P(100)$ modulo $10^9+7$.

[Project Euler #902](https://projecteuler.net/problem=902)
