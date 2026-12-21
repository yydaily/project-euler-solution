## Removing Trits

Each of two players starts with two positive integers. On a turn, remove one ternary digit. A zero may be removed from your own paper, a one from your opponent's, and a two from either. Discard leading zeros. Zero has no legal move and a player with no move loses. A position is fair if either starting player loses under optimal play. The two papers are distinguished but the numbers on each are unordered. For instance $(1,5\mid2,4)$ is fair. Let $F(N)$ count fair positions with all initial entries at most $N$. Given $F(5)=21$, determine $F(10^5)$. See also Problem 882.

[Project Euler #963](https://projecteuler.net/problem=963)
