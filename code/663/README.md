## Sums of Subarrays

Let $t_0=t_1=0,t_2=1$ and $t_k=t_{k-1}+t_{k-2}+t_{k-3}$ for $k\ge3$. Start with a zero array of length $n$, indexed from zero. Step $i$ adds $2(t_{2i-1}\bmod n)-n+1$ at index $t_{2i-2}\bmod n$. Let $M_n(i)$ be the maximum sum of a nonempty contiguous subarray after this step.

For $n=5$ the first six updates are $(0,-4),(1,-2),(2,4),(2,2),(4,4),(1,4)$, giving maxima $0,0,4,6,10,12$. Define $S(n,l)=\sum_{i=1}^l M_n(i)$. We have $S(5,6)=32,S(5,100)=2416,S(14,100)=3881,S(107,1000)=1618572$. Find $S(10000003,10200000)-S(10000003,10000000)$.

[Project Euler #663](https://projecteuler.net/problem=663)
