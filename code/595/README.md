## Incremental Random Sort

A deck numbered from $1$ to $n$ starts in a uniformly random permutation. If sorted, stop. Otherwise glue together every run of consecutive numbers already in ascending order without gaps. For example, in $4123756$ the cards $123$ are attached, as are $56$.

Throw the deck into the air and gather the single cards and bundles in a uniformly random order. Each bundle remains attached in its original internal order. Check for new runs and repeat until sorted.

Let $S(n)$ be the expected number of shuffles, with the first check occurring before any shuffle. Given $S(1)=0$, $S(2)=1$ and $S(5)=4213/871$, find $S(52)$ to eight decimal places.

[Project Euler #595](https://projecteuler.net/problem=595)
