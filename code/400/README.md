## Fibonacci Tree Game

The Fibonacci tree $T(0)$ is empty, $T(1)$ consists of one node, and for $k\ge2$ the root of $T(k)$ has children $T(k-1)$ and $T(k-2)$.

Two players take turns deleting a node together with all its descendants. Whoever has to take the root of the entire tree loses. The diagram shows the winning first moves in red for $k=1$ through 6.

![Winning first moves on Fibonacci trees](0400_winning.png)

Let $f(k)$ count first moves on $T(k)$ leaving the opponent without a winning strategy. Given $f(5)=1$ and $f(10)=17$, find the last eighteen digits of $f(10000)$.

[Project Euler #400](https://projecteuler.net/problem=400)
