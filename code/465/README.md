## Polar Polygons

The kernel of a polygon consists of those points from which its whole boundary is visible. Call a polygon polar if the origin lies strictly inside its kernel. Consecutive vertices may be collinear, but the polygon must have positive area and cannot intersect itself.

![Five polygon kernels](0465_polygons.png)

Only the first drawing is polar. It has three consecutive vertices on a line. The next three kernels do not contain the origin strictly inside, and the last polygon has an empty kernel.

Let $P(n)$ count polar polygons with integer vertices $(x,y)$ satisfying $|x|,|y|\le n$. Different edge sets count separately, even if they bound the same region. For instance, inserting $(1,0)$ on the closing edge of $[(0,0),(0,3),(1,1),(3,0)]$ changes the edge set.

We have $P(1)=131$, $P(2)=1648531$, $P(3)=1099461296175$ and $P(343)\bmod 1000000007=937293740$. Find $P(7^{13})\bmod 1000000007$.

[Project Euler #465](https://projecteuler.net/problem=465)
