## Self Describing Sequences

For distinct positive $a,b$, start with $a$ and alternate runs of $a$ and $b$. The list of run lengths must equal the sequence itself. For $a=2,b=3$ the first runs are $22,33,222,333,22,33,\ldots$.

Write $T(a,b,N)$ for the sum of the first $N$ terms. Then $T(2,3,10)=25$, $T(4,2,10^4)=30004$ and $T(5,8,10^6)=6499871$. Sum $T(a,b,22332223332233)$ over ordered pairs of distinct $a,b$ between 2 and 223 inclusive, modulo $2233222333$.

[Project Euler #943](https://projecteuler.net/problem=943)
