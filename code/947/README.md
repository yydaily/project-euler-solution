## Fibonacci Residues

Start with $g(0)=a,g(1)=b$ in $[0,m)$ and iterate $g(n)=(g(n-1)+g(n-2))\bmod m$. Let $p(a,b,m)$ be the least period. For example $(0,1)$ modulo 8 gives the repeating block $0,1,1,2,3,5,0,5,5,2,7,1$ of length 12.

Sum $p(a,b,m)^2$ over all ordered initial pairs to get $s(m)$, and let $S(M)=\sum_{m=1}^M s(m)$. Given $s(3)=513$, $s(10)=225820$, $S(3)=542$ and $S(10)=310897$, find $S(10^6)$ modulo $999999893$.

[Project Euler #947](https://projecteuler.net/problem=947)
