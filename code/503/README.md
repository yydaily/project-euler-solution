## Compromise or Persist

Alice draws without replacement from cards numbered $1$ to $n$. After each uniformly random draw she learns only how many earlier cards had higher values. She can stop and score the current value or discard it and continue. The last draw forces her to stop.

Let $F(n)$ be the minimum expected score. For three cards she discards the first, keeps the second only if it is smaller than the first, and otherwise takes the third. This gives $F(3)=5/3$. Also $F(4)=15/8$ and $F(10)\approx2.5579365079$. Compute $F(10^6)$ to ten decimal places.

[Project Euler #503](https://projecteuler.net/problem=503)
