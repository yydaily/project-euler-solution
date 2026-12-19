## Powers with Trailing Digits

For an integer $n\ge2$, define $f(n)$ as the largest $x$ with $0<x<10^9$ such that the nine trailing digits of $n^x$ spell $x$, padded with leading zeros when necessary. Set $f(n)=0$ if no such $x$ exists.

Examples are $f(4)=411728896$, $f(10)=0$ and $f(157)=743757$, with the last result corresponding to the suffix 000743757. Also $\sum_{n=2}^{1000} f(n)=442530011399$.

Find $\sum_{n=2}^{1000000}f(n)$.

[Project Euler #455](https://projecteuler.net/problem=455)
