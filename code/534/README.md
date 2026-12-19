## Weak Queens

Classical queens give $92$ arrangements on an eight by eight board and two on a four by four board, counting rotations and reflections separately. On an $n$ by $n$ board a weak queen with weakness $0\le w<n$ attacks its entire row but only up to $n-1-w$ squares vertically or diagonally. For instance when $w=1$ a queen on the bottom row cannot attack the top row.

Let $Q(n,w)$ count arrangements of $n$ such mutually non-attacking queens. Examples are $Q(4,0)=2$, $Q(4,2)=16$ and $Q(4,3)=256$. Let $S(n)=\sum_{w=0}^{n-1}Q(n,w)$. Given $S(4)=276$ and $S(5)=3347$, find $S(14)$.

[Project Euler #534](https://projecteuler.net/problem=534)
