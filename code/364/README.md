## Comfortable Distance

There are $N$ seats in one row. Each of $N$ people arrives in turn and takes a vacant seat. The person must choose a seat having as few occupied immediate neighbours as possible. A seat with no occupied neighbours has priority, followed by a seat with one occupied neighbour, then a seat with two. Any tie may be broken freely.

Let $T(N)$ count the possible seating orders. The diagram illustrates all $T(4)=8$ orders.

![The eight seating orders for four seats](0364_comf_dist.gif)

Given $T(10)=61632$ and $T(1000)\bmod 100000007=47255094$, find $T(10^6)\bmod 100000007$.

[Project Euler #364](https://projecteuler.net/problem=364)
