## Left vs Right II

Left and Right play on several words over L and R. In one turn Left may delete a prefix of each word, and Right may delete a suffix of each word. Some deletions may be empty but at least one letter must be removed in total, and no word may become empty. When each word has one letter, the majority letter decides the winner.

Let $G(n,k)$ count ordered lists of $k$ length-$n$ words where Right can win with Left starting. Here $k$ is odd. For $(2,3)$ the winning triples, up to order, are (LL,RR,RR), (LR,LR,LR), (LR,LR,RR), (LR,RR,RR), (RL,RR,RR) and (RR,RR,RR), giving 14 orderings. Also $G(4,3)=496$ and $G(8,5)=26359197010$. Find $G(20,7)$ modulo $1001001011$.

[Project Euler #949](https://projecteuler.net/problem=949)
