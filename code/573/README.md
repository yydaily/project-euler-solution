## Unfair Race

There are $n$ runners. Runner $k$ has speed $k/n$ for $1\le k\le n$. Draw $n$ independent uniform starting positions on a unit track. Assign the one closest to the finish to runner $1$, the next closest to runner $2$, and so on. Whoever reaches the finish first wins.

The expected winning time is $1/2$ for every $n$. Every runner has expected time $n/(n+1)$, yet their chances of winning differ. Write $P_{n,k}$ for runner $k$'s chance and $E_n=\sum_{k=1}^n kP_{n,k}$ for the expected number of the winner.

For $n=3$ these probabilities are $4/9,2/9,1/3$, giving $E_3=17/9$. Also $E_4=2.21875$, $E_5=2.5104$ and $E_{10}=3.66021568$. Find $E_{1000000}$ rounded to four decimal places.

[Project Euler #573](https://projecteuler.net/problem=573)
