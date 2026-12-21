## DistribuNim II

From at least two nonempty piles, remove exactly as many stones as the current smallest pile contains. No pile may become empty. A player who cannot move loses. For example $(2,2,4)$ may become $(1,1,4),(1,2,3),(2,1,3)$ or $(2,2,2)$.

Let $t(n)$ be the smallest $k\ge0$ making $n$ piles of size $n$ together with one pile of size $n+k$ a losing position. Given $t(1)=t(2)=0$, $t(3)=2$ and $S(10)=361522$ for $S(N)=\sum_{n=1}^{2^N}t(n)$, compute $S(10^4)$ modulo $900497239$.

[Project Euler #900](https://projecteuler.net/problem=900)
