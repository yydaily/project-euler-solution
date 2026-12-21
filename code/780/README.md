## Toriangulations

Identify opposite sides of an $a\times b$ rectangle to form a torus. Tile it by unit equilateral triangles. Examples with 2, 4 and 14 triangles have dimensions $1\times\sqrt3/2$, $\sqrt3\times1$ and approximately $2.8432\times2.1322$.

![Two triangles](0780_sample-small-1.png)
![Four triangles](0780_sample-small-2.png)
![Fourteen triangles](0780_sample-small-3.png)

Two tilings on the same torus are equivalent if the triangles can move continuously between them without leaving gaps or overlapping.

![Continuous motion](0780_animation.gif)

Let $F(n)$ count equivalence classes over all dimensions with $n$ triangles. The eight classes for $n=6$ are shown below.

![Eight classes](0780_t6-all.png)

Define $G(N)=\sum_{n=1}^N F(n)$. Given $G(6)=14$, $G(100)=8090$ and $G(10^5)\equiv645124048\pmod{10^9+7}$, compute $G(10^9)$ modulo $10^9+7$.

[Project Euler #780](https://projecteuler.net/problem=780)
