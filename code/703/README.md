## Circular Logic II

For $n\ge3$ let $B=\{\mathrm{false},\mathrm{true}\}$. Map each $x=(b_1,\ldots,b_n)\in B^n$ to $f(x)=(b_2,\ldots,b_n,b_1\land(b_2\oplus b_3))$, where $\land$ means AND and $\oplus$ means XOR.

Let $S(n)$ count the functions $T:B^n\to B$ for which $T(x)\land T(f(x))$ is false for every $x$. Given $S(3)=35$ and $S(4)=2118$, find $S(20)$ modulo $1\,001\,001\,011$.

[Project Euler #703](https://projecteuler.net/problem=703)
