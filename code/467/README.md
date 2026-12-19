## Superinteger

Call $s$ a superinteger of $n$ if deleting some digits from $s$ without reordering can leave exactly the digits of $n$. For example, $2718281828$ contains $18828$ in this way, but $314159$ does not contain $151$.

Let $p(i)$ and $c(i)$ denote the $i$th prime and composite number. The first ten primes are $2,3,5,7,11,13,17,19,23,29$, and the first ten composites are $4,6,8,9,10,12,14,15,16,18$. Replace each number by its digital root, then concatenate the first $n$ digits of each sequence to make $P_n$ and $C_n$. Thus $P_{10}=2357248152$ and $C_{10}=4689135679$.

Write $f(n)$ for the least positive integer that is a superinteger of both. We have $f(10)=2357246891352679$ and $f(100)\bmod 1000000007=771661825$.

Find $f(10000)\bmod 1000000007$.

[Project Euler #467](https://projecteuler.net/problem=467)
