## Removing Bits

Start with $i$ copies of each integer $1\le i\le n$. Dr. One moves first, deleting a binary one from any number. Dr. Zero deletes a binary zero or spends a skip to pass. Leading zeros disappear and the number zero has no moves. A player without a move loses.

Let $S(n)$ be the fewest skips that guarantee Dr. Zero a win. For $n=2$ one play is $[1,2,2]\to[1,0,2]\to[1,0,1]\to[1,0,0]$, followed by a skip, a deletion and another skip. Given $S(2)=2$, $S(5)=17$ and $S(10)=64$, find $S(10^5)$.

[Project Euler #882](https://projecteuler.net/problem=882)
