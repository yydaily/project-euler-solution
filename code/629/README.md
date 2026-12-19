## Scatterstone Nim

Alice and Bob alternate, Alice first, starting with any unordered collection of heaps totalling $n$ stones. On a turn split one heap into $2$ through $k$ nonempty heaps of arbitrary sizes. Thus $4$ may become $(1,3)$ or $(2,2)$, also $(1,1,2)$ for $k\ge3$ and $(1,1,1,1)$ for $k\ge4$. A player unable to move loses.

Let $f(n,k)$ count starts from which Alice can force a win. For $n=5,k=2$ the winning collections are $(1,1,1,2),(1,4),(2,3)$, and for $k=3$ also $(1,1,3),(5)$, giving counts $3$ and $5$. With $g(n)=\sum_{k=2}^nf(n,k)$, we have $g(7)=66$ and $g(10)=291$. Find $g(200)$ modulo $10^9+7$.

[Project Euler #629](https://projecteuler.net/problem=629)
