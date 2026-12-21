## Pirate Treasure

A crew divides $C$ identical indivisible coins. The most senior pirate proposes a division. Everyone votes, and at least half the votes suffice. On rejection the proposer dies and the next pirate proposes. Pirates are perfectly rational, selfish and unable to cooperate or make binding promises. Death has utility $-\infty$. Survivors value their coins plus $p$ times the number of deaths.

With $n$ pirates and common $p$, let $c(n,C,p)$ be the coins of the most senior survivor and $w(n,C,p)$ the number of deaths. For $n=5,p=1/10$, five coins allow $(3,0,1,0,1)$ with no deaths. With one coin the first proposer dies and the next keeps zero.

Set $T(N,C,p)=\sum_{n=1}^N(c(n,C,p)+w(n,C,p))$. Its values at $(30,3,1/\sqrt3),(50,3,1/\sqrt{31}),(1000,101,1/\sqrt{101})$ are $190,385,142427$. Give the final nine digits of $\sum_{k=1}^6 T(10^{16},10^k+1,1/\sqrt{10^k+1})$.

[Project Euler #950](https://projecteuler.net/problem=950)
