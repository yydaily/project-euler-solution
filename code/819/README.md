## Iterative Sampling

From an $n$-tuple create a new one by independently sampling a uniformly random position of the old tuple for each new entry. For instance from $(2,2,3)$ the chance of all twos is $8/27$, and the chance of the same multiset is $4/9$. Starting from $(1,\ldots,n)$, let $E(n)$ be the expected number of rounds until all entries agree. Given $E(3)=27/7$ and $E(5)=468125/60701$, compute $E(1000)$ to six decimal places.

[Project Euler #819](https://projecteuler.net/problem=819)
