## Collatz Prefix Families

In the Collatz iteration, replace an even value by half of it and an odd value by three times it plus one. The conjecture predicts eventual entry into the cycle through 1, 4 and 2. Let $p(n)$ consist of the terms before the first power of two, including 1 among the powers. Thus $p(13)=(13,40,20,10,5)$ and $p(8)$ is empty. A counterexample would have an infinite prefix.

Two prefixes of length $m$ are in the same family exactly when every pair of positions has the same relative order in both. For example, $(6,3,10,5)$ and $(454,227,682,341)$ agree in order, but $(113,340,170,85)$ differs. Let $f(m)$ count the families. Given $f(5)=5$, $f(10)=55$ and $f(20)=6771$, find $f(90)$.

[Project Euler #494](https://projecteuler.net/problem=494)
