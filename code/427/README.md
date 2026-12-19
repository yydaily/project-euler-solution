## $n$-sequences

An $n$-sequence has length $n$ and uses integers from $1$ through $n$. There are $n^n$ choices. Define $L(S)$ to be the longest run of identical adjacent entries in a sequence $S$. For example $(1,5,5,10,7,7,7,2,3,7)$ is a $10$-sequence with $L(S)=3$.

Let $f(n)$ be the sum of $L(S)$ over all $n$-sequences. Examples are $f(3)=45$, $f(7)=1403689$ and $f(11)=481496895121$.

Find $f(7500000)\bmod 1000000009$.

[Project Euler #427](https://projecteuler.net/problem=427)
