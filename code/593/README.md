## Fleeting Medians

Let $p_k$ be the $k$th prime. For $1\le k\le n$ define $S(k)=p_k^k\bmod10007$ and $S_2(k)=S(k)+S(\lfloor k/10000\rfloor+1)$.

Denote the median of $S_2(i),\ldots,S_2(j)$ by $M(i,j)$. For example $M(1,10)=2021.5$ and $M(10^2,10^3)=4715.0$. Set $F(n,k)=\sum_{i=1}^{n-k+1}M(i,i+k-1)$. We have $F(100,10)=463628.5$ and $F(10^5,10^4)=675348207.5$.

Find $F(10^7,10^5)$, ending the answer in $.5$ for a half-integer or $.0$ for an integer.

[Project Euler #593](https://projecteuler.net/problem=593)
