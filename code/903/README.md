## Total Permutation Powers

Rank permutations of $1,\ldots,n$ lexicographically by their one-line forms, starting at one. For example $(2,1,3)$ has rank three. Write $\pi^k$ for $k$ applications of $\pi$.

Define $Q(n)=\sum_\pi\sum_{k=1}^{n!}\operatorname{rank}(\pi^k)$ over every permutation of $1,\ldots,n$. Given $Q(2)=5$, $Q(3)=88$, $Q(6)=133103808$ and $Q(10)\equiv468421536\pmod{10^9+7}$, compute $Q(10^6)$ modulo $10^9+7$.

[Project Euler #903](https://projecteuler.net/problem=903)
