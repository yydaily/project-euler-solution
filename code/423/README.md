## Consecutive Die Throws

Roll a six-sided die $n$ times and count adjacent pairs of equal results, including overlaps. The sequence $(1,1,5,6,6,6,3)$ has $c=3$ such pairs at positions $(1,2),(4,5),(5,6)$.

Let $C(n)$ count outcomes with $c\le\pi(n)$, where $\pi(n)$ counts primes at most $n$. We have $C(3)=216$, $C(4)=1290$, $C(11)=361912500$ and $C(24)=4727547363281250000$.

Put $S(L)=\sum_{n=1}^L C(n)$. Given $S(50)\bmod 1000000007=832833871$, compute $S(50000000)\bmod 1000000007$.

[Project Euler #423](https://projecteuler.net/problem=423)
