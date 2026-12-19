## Summing a Multiplicative Function

Let $f_k$ be multiplicative, so $f_k(1)=1$ and $f_k(ab)=f_k(a)f_k(b)$ for coprime $a,b$. For every prime $p$ and $e>0$ set $f_k(p^e)=p^k$. Thus $f_1(2)=f_1(4)=2$, $f_1(18)=6$ and $f_2(18)=36$.

Write $S_k(n)=\sum_{i=1}^n f_k(i)$. We have $S_1(10)=41$, $S_1(100)=3512$, $S_2(100)=208090$, $S_1(10000)=35252550$ and $\sum_{k=1}^3S_k(10^8)\equiv338787512\pmod{1000000007}$. Find $\sum_{k=1}^{50}S_k(10^{12})$ modulo $1000000007$.

[Project Euler #639](https://projecteuler.net/problem=639)
