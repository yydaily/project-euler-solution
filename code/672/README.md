## One More One

Starting with a positive integer $n$, stop at $1$. At any other step divide by $7$ when possible and add $1$ otherwise. Let $g(n)$ count additions. From $125$ the successive multiples reached are $126,21,7$, requiring $1+3+4=8$ additions. Also $g(1000)=9$ and $g(10000)=21$.

Define $S(N)=\sum_{n=1}^N g(n)$ and $H(K)=S((7^K-1)/11)$. Given $H(10)=690409338$, find $H(10^9)$ modulo $1\,117\,117\,717$.

[Project Euler #672](https://projecteuler.net/problem=672)
