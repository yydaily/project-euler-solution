## Minimum of Subsequences

Starting with $S_0=290797$, generate $S_{n+1}=S_n^2\bmod50515093$. For $i\le j$ let $A(i,j)$ be the smallest element among $S_i,S_{i+1},\ldots,S_j$.

Define $M(N)=\sum_{1\le i\le j\le N}A(i,j)$. The examples are $M(10)=432256955$ and $M(10000)=3264567774119$. Find $M(2000000000)$.

[Project Euler #375](https://projecteuler.net/problem=375)
