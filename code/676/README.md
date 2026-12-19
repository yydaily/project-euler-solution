## Matching Digit Sums

Let $d(i,b)$ sum the digits of $i$ in base $b$. For instance $9=1001_2$ gives $d(9,2)=2$, but $d(9,4)=3$. In contrast $d(17,4)=d(17,2)=2$. Let $M(n,b_1,b_2)$ sum all natural numbers $i\le n$ with equal digit sums in the two bases. Then $M(10,8,2)=18$, $M(100,8,2)=292$ and $M(10^6,8,2)=19173952$.

Find the last sixteen digits of $\sum_{k=3}^6\sum_{l=1}^{k-2}M(10^{16},2^k,2^l)$.

[Project Euler #676](https://projecteuler.net/problem=676)
