## Guessing with Sets

Two players privately choose numbers, the first from $1,\ldots,n$ and the second from $1,\ldots,m$. They alternate asking whether the opponent's number belongs to a displayed set. A correct singleton question wins immediately. The first player moves first.

Under optimal play write the first player's winning probability as $p(m,n)$. Examples are $p(1,n)=1$, $p(m,1)=1/m$ and $p(7,5)\approx0.51428571$. Evaluate $\sum_{i=0}^{20}\sum_{j=0}^{20}p(7^i,5^j)$ to eight decimal places.

[Project Euler #848](https://projecteuler.net/problem=848)
