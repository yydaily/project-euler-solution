## Pythagorean Quadrilaterals

A right triangle on a circle of radius $r$ has squared side lengths summing to $8r^2$. Call a cyclic quadrilateral Pythagorean when its four squared side lengths also sum to $8r^2$. Let $f(r)$ count such quadrilaterals with four distinct integer-coordinate vertices on the circle centred at the origin.

For example, $f(1)=f(\sqrt2)=1$, $f(\sqrt5)=38$ and $f(5)=167$. Two examples for $r=\sqrt5$ follow.

![First example](0723_1.png)

![Second example](0723_2.png)

Let $S(n)=\sum_{d\mid n}f(\sqrt d)$. Given $S(325)=2370$ and $S(1105)=5535$, evaluate $S(1411033124176203125)$, where the argument equals $5^6\cdot13^3\cdot17^2\cdot29\cdot37\cdot41\cdot53\cdot61$.

[Project Euler #723](https://projecteuler.net/problem=723)
