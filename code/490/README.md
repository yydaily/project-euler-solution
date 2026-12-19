## Jumping Frog

Stones numbered 1 to $n$ stand one unit apart in order. A frog begins at 1, visits every stone exactly once and finishes at $n$. Each jump may go forward or backward by one, two or three units. Write $f(n)$ for the number of routes.

For $n=6$ there are 14 possibilities. Omitting the initial 1 and final 6, the intermediate orders are 2345, 2354, 2435, 2453, 2534, 2543, 3245, 3254, 3425, 3524, 4235, 4253, 4325 and 4523. Also $f(10)=254$ and $f(40)=1439682432976$.

Define $S(L)=\sum_{n=1}^L f(n)^3$. The values at 10 and 20 are 18230635 and 104207881192114219. Modulo $10^9$, the values at 1000 and 1000000 are 225031475 and 363486179. Find $S(10^{14})\bmod 10^9$.

[Project Euler #490](https://projecteuler.net/problem=490)
