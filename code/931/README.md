## Totient Graph

Make a graph whose vertices are the positive divisors of $n$. Join $a$ to $b$ when $a/b$ is prime and give that edge weight $\phi(a)-\phi(b)$, using Euler's totient. Write $t(n)$ for the total edge weight. For example $t(45)=52$.

![Divisor graph of 45](0931_totientgraph.png)

Let $T(N)=\sum_{n=1}^N t(n)$. Given $T(10)=26$ and $T(100)=5282$, compute $T(10^{12})$ modulo $715827883$.

[Project Euler #931](https://projecteuler.net/problem=931)
