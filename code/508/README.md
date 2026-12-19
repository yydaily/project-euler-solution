## Integers in Base $i-1$

Every Gaussian integer $a+bi$ has a unique representation $\sum_{k=0}^{n-1}d_k(i-1)^k$ with binary digits and no leading zero, except for zero itself. The strings for $11+24i$, $24-11i$, $8$, $-5$ and $0$ are 111010110001101, 110010110011, 111000000, 11001101 and 0.

Let $f$ count the ones in this representation, so $f(11+24i)=9$ and $f(24-11i)=7$. Sum $f(a+bi)$ over all integers $|a|,|b|\le L$ to obtain $B(L)$. Given $B(500)=10795060$, find $B(10^{15})\bmod1000000007$.

[Project Euler #508](https://projecteuler.net/problem=508)
