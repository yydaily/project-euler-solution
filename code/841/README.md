## Regular Star Polygons

For coprime $p>2q>0$, join every $q$-th vertex of a regular $p$-gon so the path winds $q$ times. Color regions alternately across every edge segment, leaving the exterior uncolored. Let $A(p,q)$ be the colored area when the center is one unit from each edge midpoint.

![Alternating shading for the eight-point star](0841_star_polygon_8_3.png)

For $\{8/3\}$ the central octagon contributes $8(\sqrt2-1)$ and each of eight kites adds $2(\sqrt2-1)$. Thus $A(8,3)\approx9.9411254970$. Also $A(130021,50008)\approx10.9210371479$. Using $F_1=F_2=1$ for the Fibonacci sequence, evaluate $\sum_{n=3}^{34}A(F_{n+1},F_{n-1})$ to ten decimal places.

[Project Euler #841](https://projecteuler.net/problem=841)
