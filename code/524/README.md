## First Sort II

Starting at the front, scan adjacent pairs. At the first inversion move the smaller member to the front and restart. Stop when the list is sorted. Write $F(L)$ for the number of moves. For example $(4,1,3,2)$ passes through $(1,4,3,2),(3,1,4,2),(1,3,4,2),(2,1,3,4)$ to reach $(1,2,3,4)$ in five moves.

Index permutations of $1,\ldots,n$ lexicographically from $1$ to $n!$ by $I_n(P)$. Let $Q(n,k)$ be the smallest index of a permutation with $F(P)=k$, undefined when none exists. For $n=4$ the move counts in order are $0,4,2,2,6,4,1,5,1,1,5,3,3,3,2,2,3,2,7,5,6,4,4,3$, so $Q(4,k)$ for $k=0,\ldots,7$ is respectively $1,7,3,12,2,8,5,19$. Let $R(k)$ be the minimum defined $Q(n,k)$ over all $n$. Find $R(12^{12})$.

[Project Euler #524](https://projecteuler.net/problem=524)
