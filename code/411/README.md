## Uphill Paths

For a positive integer $n$, put a station at $(2^i\bmod n,3^i\bmod n)$ for every $0\le i\le2n$. Coincident stations count only once. A path runs from $(0,0)$ to $(n,n)$ without either coordinate decreasing. Write $S(n)$ for the largest number of stations on such a path.

For $n=22$ there are 11 distinct stations and the best path visits 5, as illustrated below.

![An optimal uphill path](0411_longpath.png)

Given also $S(123)=14$ and $S(10000)=48$, find $\sum_{k=1}^{30}S(k^5)$.

[Project Euler #411](https://projecteuler.net/problem=411)
