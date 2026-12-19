## Rudin-Shapiro Sequence

Let $a(n)$ count adjacent pairs of ones in the binary representation of $n$, allowing overlaps. Thus 5, 6 and 7 have counts 0, 1 and 2. The Rudin–Shapiro sequence is $b(n)=(-1)^{a(n)}$. Write $s(n)=\sum_{i=0}^n b(i)$.

| $n$ | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| $a(n)$ | 0 | 0 | 0 | 1 | 0 | 0 | 1 | 2 |
| $b(n)$ | 1 | 1 | 1 | -1 | 1 | 1 | -1 | 1 |
| $s(n)$ | 1 | 2 | 3 | 2 | 3 | 4 | 3 | 4 |

Every value of $s$ is positive and each positive integer $t$ occurs exactly $t$ times. Let $g(t,c)$ be the zero-based index of its $c$th occurrence for $1\le c\le t$. Examples are $g(3,3)=6$, $g(4,2)=7$ and $g(54321,12345)=1220847710$.

Use $F(0)=F(1)=1$ and $F(n)=F(n-1)+F(n-2)$ for $n>1$. Define $GF(t)=g(F(t),F(t-1))$. Find $\sum_{t=2}^{45}GF(t)$.

[Project Euler #384](https://projecteuler.net/problem=384)
