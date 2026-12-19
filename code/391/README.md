## Hopping Game

Let $s_k$ count all ones in the binary representations of $0$ through $k$. For example, $0,1,10,11,100,101$ contain seven ones, so $s_5=7$. The sequence $S$ begins $0,1,2,4,5,7,9,12,\ldots$.

Two players start with a counter at 0. On each turn add an integer from 1 through $n$, keeping the counter in $S$. A player unable to move loses. For $n=5$, a possible opening is $0\to4\to9\to12$.

Let $M(n)$ be the largest winning opening increment, or 0 if none exists. Given $M(2)=2,M(7)=1,M(20)=4$ and $\sum_{n=1}^{20} M(n)^3=8150$, find $\sum_{n=1}^{1000} M(n)^3$.

[Project Euler #391](https://projecteuler.net/problem=391)
