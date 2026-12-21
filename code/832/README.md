## Mex Sequence

Start with an empty set. In each round insert its smallest missing positive integer $a$. Choose the least positive $b$ for which both $b$ and the bitwise XOR $a\oplus b$ are still absent, and insert both. The first triple is $(1,2,3)$ and the next begins with $4,8$.

Let $M(n)$ sum all numbers after $n$ rounds. Given $M(10)=642$ and $M(1000)=5432148$, compute $M(10^{18})$ modulo $1000000007$.

[Project Euler #832](https://projecteuler.net/problem=832)
