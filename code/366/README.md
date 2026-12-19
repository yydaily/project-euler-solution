## Stone Game III

Anton and Bernhard play with a pile of $n$ stones. On the opening turn the first player must take at least one stone and leave at least one. On each subsequent turn the player must take a positive number of stones, at most twice the amount taken on the preceding turn. Taking the last stone wins.

For $n=5$, an opening of two or more lets the opponent take the rest. After an opening of one, the opponent can also take one, leaving three. The first player may take only one or two, and the opponent wins on the next turn. Thus five is a losing position. With $n=17$, either one or four is a winning opening.

Define $M(n)$ as the largest winning opening move, or zero if the first player cannot force a win. Given $\sum_{n=1}^{100}M(n)=728$, compute $\sum_{n=1}^{10^{18}}M(n)$ modulo $10^8$.

[Project Euler #366](https://projecteuler.net/problem=366)
