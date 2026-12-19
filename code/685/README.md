## Inverse Digit Sum II

In increasing order the numbers whose decimal digits sum to ten begin $19,28,37,46,55,64,73,82,91,109,118,\dots$. Write $f(n,m)$ for the $m$th smallest number with digit sum $n$. Thus $f(10,1)=19$, $f(10,10)=109$ and $f(10,100)=1423$.

Define $S(k)=\sum_{n=1}^k f(n^3,n^4)$. We have $S(3)=7128$ and $S(10)\equiv32287064\pmod{1\,000\,000\,007}$. Find $S(10000)$ modulo that prime.

[Project Euler #685](https://projecteuler.net/problem=685)
