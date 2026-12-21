## Larger Digit Permutation II

Let $B(n)$ be the least larger integer with the same decimal digits as $n$, or zero when there is no such integer. Thus $B(245)=254$ and $B(542)=0$.

Starting with $a_0=0$, set $a_n=a_{n-1}^2+2$. Let $U(N)=\sum_{n=1}^N B(a_n)$. Given $U(10)\equiv543870437\pmod{10^9+7}$, compute $U(10^{16})$ modulo $10^9+7$.

[Project Euler #924](https://projecteuler.net/problem=924)
