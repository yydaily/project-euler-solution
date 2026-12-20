## Standing on the Shoulders of Trolls

There are $N$ trolls in a pit of depth $D_N$. Troll $n$ has shoulder height $h_n$, arm length $l_n$ and IQ $q_n$. They can stand on one another's shoulders. A troll who reaches the rim with its hands can escape and no longer helps the others. Let $Q(N)$ be the maximum total IQ of those who escape.

For $0\le n<N$, define $r_i=((5^i\bmod1000000007)\bmod101)+50$, $(h_n,l_n,q_n)=(r_{3n},r_{3n+1},r_{3n+2})$ and $D_N=\sum_n h_n/\sqrt2$. The first troll has values $(51,55,75)$. Given $Q(5)=401$ and $Q(15)=941$, find $Q(1000)$.

[Project Euler #732](https://projecteuler.net/problem=732)
