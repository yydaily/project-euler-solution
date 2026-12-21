## XO Game

Start with $k$ blank strips of lengths $n_1,\ldots,n_k$. X and O alternate, X first. Each draws their own symbol in a blank cell in red or blue. Adjacent marks must differ in both symbol and colour. While any strip remains completely blank, the next move must start one such strip. A player with no move loses.

Let $P(K,N)$ count nondecreasing tuples of lengths from 1 to $N$, with $1\le k\le K$, for which X can force a win. Given $P(2,4)=7$ and $P(5,10)=901$, find $P(10^7,10^7)$ modulo $1234567891$.

[Project Euler #976](https://projecteuler.net/problem=976)
