## Smooth Divisors of Binomial Coefficients

An integer is $B$-smooth when every prime factor is at most $B$. Let $S_B(x)$ denote the largest $B$-smooth divisor of $x$. For example, $S_1(10)=1$, $S_4(2100)=12$ and $S_{17}(2496144)=5712$.

For the binomial coefficients in row $n$, define

$F(n)=\sum_{B=1}^n\sum_{r=0}^n S_B\left(\binom nr\right)$.

We have $F(11)=3132$. Modulo $1000000993$, the values of $F(1111)$ and $F(111111)$ are $706036312$ and $22156169$.

Find $F(11111111)\bmod 1000000993$.

[Project Euler #468](https://projecteuler.net/problem=468)
