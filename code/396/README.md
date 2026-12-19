## Weak Goodstein Sequence

The weak Goodstein sequence starting at a positive integer $n$ has $g_1=n$. For $k>1$, read the base-$k$ digits of $g_{k-1}$ in base $k+1$ and subtract one to obtain $g_k$. Every such sequence eventually reaches zero.

For $n=6$, the first terms are $6,11,17,25,\ldots$ since $110_2$ becomes $110_3-1=11$, $102_3$ becomes $102_4-1=17$, and $101_4$ becomes $101_5-1=25$.

Let $G(n)$ count the nonzero terms. Given $G(2)=3$, $G(4)=21$, $G(6)=381$ and $\sum_{n=1}^7 G(n)=2517$, find the last nine digits of $\sum_{n=1}^{15}G(n)$.

[Project Euler #396](https://projecteuler.net/problem=396)
