## Irregular Star Polygons

Take $n$ equally spaced points on a circle and visit each once on a closed polygonal tour. The points are fixed, so rotations and reflections may give different polygons. Each self-intersection contributes one, even if several edges pass through it. Write $T(n)$ for the total over all polygons.

![Twelve tours on five points](0842_5-agons.jpg)

The twelve pentagons have 20 intersections altogether. The hexagon below has four.

![A hexagon with four intersections](0842_6-agon.jpg)

Given $T(8)=14640$, compute $\sum_{n=3}^{60}T(n)$ modulo $1000000007$.

[Project Euler #842](https://projecteuler.net/problem=842)
