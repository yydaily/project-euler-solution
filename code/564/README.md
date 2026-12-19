## Maximal Polygons

Split a segment of length $2n-3$ into $n$ positive integer lengths for $n\ge3$, uniformly among all $\binom{2n-4}{n-1}$ ordered splits. Use them in order as consecutive sides of a convex polygon whose area is maximized. Let $E(n)$ be the expected maximum area.

For $n=3$ the only split gives an equilateral triangle with area $\sqrt3/4$, so $E(3)=0.433013$. For $n=4$ the four splits all have sides $1,1,1,2$ in some order and area $3\sqrt3/4$, giving $E(4)=1.299038$. Define $S(k)=\sum_{n=3}^k E(n)$. Given $S(3)=0.433013$, $S(4)=1.732051$, $S(5)=4.604767$ and $S(10)=66.955511$, find $S(50)$ to six decimal places.

[Project Euler #564](https://projecteuler.net/problem=564)
