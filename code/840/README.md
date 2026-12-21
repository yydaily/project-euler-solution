## Sum of Products

An integer partition is an unordered sum of positive parts, with repetitions allowed. Define $D(1)=1$, $D(p)=1$ for primes and $D(ab)=bD(a)+aD(b)$ for $a,b>1$.

Weight a partition by the product of $D$ over its parts. Let $G(n)$ sum the weights of the partitions of $n$ and put $S(N)=\sum_{n=1}^N G(n)$. Given $G(10)=164$ and $S(10)=396$, compute $S(50000)$ modulo $999676999$.

[Project Euler #840](https://projecteuler.net/problem=840)
