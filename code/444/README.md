## The Roundtable Lottery

Around a table, $p$ players receive a random permutation of scratch tickets worth the distinct amounts £1 through £$p$. Each wants to maximize the expected prize they take away. One player starts and the others act in order around the table.

A player may reveal their own ticket publicly. Alternatively they may give their unrevealed ticket to an earlier player, take that player's revealed ticket and leave immediately. The earlier player reveals the replacement at once. When all prizes are known, those still seated keep their current tickets.

Let $E(p)$ be the expected number still seated at the end under optimal play. For example $E(111)$ is $5.2912$ to five significant figures. Set $S_1(N)=\sum_{p=1}^N E(p)$ and $S_k(N)=\sum_{p=1}^N S_{k-1}(p)$ for $k>1$.

Find $S_{20}(10^{14})$ in scientific notation with ten significant figures and a lowercase e. For instance $S_3(100)$ would be written as 5.983679014e5.

[Project Euler #444](https://projecteuler.net/problem=444)
