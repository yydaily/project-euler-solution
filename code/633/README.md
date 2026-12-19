## Square Prime Factors II

A square prime factor of $n$ is a prime $p$ with $p^2\mid n$. Thus $1500=2^2\cdot3\cdot5^3$ has two, $2$ and $5$. Let $C_k(N)$ count integers from $1$ to $N$ having exactly $k$ such factors. The ratio $C_k(N)/N$ approaches $c_k^\infty$. Some counts are given below.

| $N$ | $k=0$ | $k=1$ | $k=2$ | $k=3$ | $k=4$ |
|---|---|---|---|---|---|
| $10$ | 7 | 3 | 0 | 0 | 0 |
| $10^2$ | 61 | 36 | 3 | 0 | 0 |
| $10^3$ | 608 | 343 | 48 | 1 | 0 |
| $10^4$ | 6083 | 3363 | 533 | 21 | 0 |
| $10^5$ | 60794 | 33562 | 5345 | 297 | 2 |
| $10^6$ | 607926 | 335438 | 53358 | 3218 | 60 |
| $10^7$ | 6079291 | 3353956 | 533140 | 32777 | 834 |
| $10^8$ | 60792694 | 33539196 | 5329747 | 329028 | 9257 |
| $10^9$ | 607927124 | 335389706 | 53294365 | 3291791 | 95821 |

The limiting ratios for $k=0,\ldots,4$ are $6/\pi^2$, approximately $0.33539$, $0.053293$, $0.0032921$ and $0.000097046$. Find $c_7^\infty$ to five significant digits using scientific notation, e.g. $0.000123456789$ becomes 1.2346e-4.

[Project Euler #633](https://projecteuler.net/problem=633)
