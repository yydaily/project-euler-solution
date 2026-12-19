## Ellipses Inside Triangles

Every plane triangle contains a unique inscribed ellipse of maximum area. The foci of an ellipse are two points such that the sum of the distances from a boundary point to those two points is constant.

![Triangle and its largest inscribed ellipse](0385_ellipsetriangle.png)

Consider integer-coordinate triangles with every coordinate between $-n$ and $n$ whose maximum-area ellipse has foci $(\sqrt{13},0)$ and $(-\sqrt{13},0)$. Let $A(n)$ be the sum of their areas.

For $n=8$, the triangles have vertices $(-4,-3),(-4,3),(8,0)$ and $(4,3),(4,-3),(-8,0)$. Each has area 36, giving $A(8)=72$. Other examples are $A(10)=252$, $A(100)=34632$ and $A(1000)=3529008$.

Find $A(10^9)$.

[Project Euler #385](https://projecteuler.net/problem=385)
