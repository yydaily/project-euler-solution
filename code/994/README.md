## Counting Triangles

Join each $(i,1)$ for $1\le i\le m$ to every $(j,2)$ for $1\le j\le n$ by a straight segment. Count all triangles formed by the segments, including subdivided ones, and call this number $T(m,n)$.

![Eight triangles for two and three points](0994_CountingTriangles3.jpg)

Here four triangles are empty and four are subdivided, so $T(2,3)=8$. Also $T(3,5)=146$ and $T(12,23)=756716$. Compute $T(1234\cdot10^8,2345\cdot10^8)$ modulo $10^9+7$.

[Project Euler #994](https://projecteuler.net/problem=994)
