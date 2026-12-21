## Removing Cubes

Repeatedly subtract the largest cube not exceeding the current positive integer until zero is reached. Let $D(n)$ count the steps. The chain $100\to36\to9\to1\to0$ gives $D(100)=4$.

Let $S(N)=\sum_{1\le n<N}D(n)$. Given $S(100)=512$, find $S(10^{17})$.

[Project Euler #884](https://projecteuler.net/problem=884)
