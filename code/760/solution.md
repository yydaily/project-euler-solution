## Sum over Bitwise Operators

For nonnegative integers let $g(m,n)=(m\oplus n)+(m\vee n)+(m\wedge n)$, using bitwise XOR, OR and AND. Set $G(N)=\sum_{n=0}^N\sum_{k=0}^n g(k,n-k)$. Given $G(10)=754$ and $G(100)=583766$, find $G(10^{18})$ modulo $1\,000\,000\,007$.

[Project Euler #760](https://projecteuler.net/problem=760)
