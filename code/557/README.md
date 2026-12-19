## Cutting Triangles

Cut a triangle with two lines from two of its vertices to the opposite sides. The pieces are three triangles and a quadrilateral. Require all four areas to be positive integers. Let $a$ be the area of the triangle between the two starting vertices, $d$ that of the quadrilateral, and $b\le c$ those of the other two triangles.

![Triangle cuts](0557-triangle.gif)

For total area $55$ the only quadruples are $(22,8,11,14)$, shown above, and $(20,2,24,9)$. Let $S(n)$ sum the original area $a+b+c+d$ over all valid quadruples with total at most $n$. Given $S(20)=259$, find $S(10000)$.

[Project Euler #557](https://projecteuler.net/problem=557)
