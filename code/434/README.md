## Rigid Graphs

In a planar embedding, vertices act as freely rotating hinges and edges as rigid rods. The graph is flexible if a continuous motion can change the distance between two non-adjacent vertices while preserving all edge lengths. Otherwise it is rigid.

![A flexible grid](0434_rigid.gif)

A rectangular grid can be made rigid by bracing selected cells with diagonals. Within a braced cell, the two orientations and using both diagonals are counted as one choice. The following are the $19$ possibilities for a $2\times3$ grid.

![The 19 rigid grids](0434_rigid23.png)

Let $R(m,n)$ count the bracing patterns that make the $m\times n$ grid rigid. We have $R(2,3)=19$ and $R(5,5)=23679901$. Set $S(N)=\sum_{i=1}^N\sum_{j=1}^N R(i,j)$, so $S(5)=25021721$. Compute $S(100)\bmod1000000033$.

[Project Euler #434](https://projecteuler.net/problem=434)
