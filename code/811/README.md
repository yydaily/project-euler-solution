## Bitwise Recursion

Let $b(n)$ be the largest power of two dividing $n$. Define $A(0)=1$, $A(2n+1)=A(n)$ and $A(2n)=3A(n)+5A(2n-b(n))$ for $n>0$ in the even case. Set $H(t,r)=A((2^t+1)^r)$. Given $H(3,2)=636056$, evaluate $H(10^{14}+31,62)$ modulo 1000062031.

[Project Euler #811](https://projecteuler.net/problem=811)
