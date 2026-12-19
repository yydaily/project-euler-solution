## Unbalanced Nim

Two players alternate, removing a positive number of stones from one of three heaps. A move that leaves two heaps equal is forbidden. Play stops at a permutation of $(0,1,2)$. For example, $(2,4,5)$ loses under optimal play. One possible game continues through $(2,4,3),(0,4,3),(0,2,3),(0,2,1)$.

For all losing triples with $0<a<b<c<N$, add up $a+b+c$ to obtain $F(N)$. At $N=8$ the four triples $(1,3,5),(1,4,6),(2,3,6),(2,4,5)$ give $F(8)=42$. Also $F(128)=496062$. Compute the final nine digits of $F(10^{18})$.

[Project Euler #488](https://projecteuler.net/problem=488)
