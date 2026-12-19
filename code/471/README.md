## Triangle Inscribed in Ellipse

A triangle $ABC$ is inscribed in $x^2/a^2+y^2/b^2=1$ with integers $0<2b<a$. Its incircle has centre $(2b,0)$ and vertex $A$ is $(a/2,\sqrt3\,b/2)$. Denote the inradius by $r(a,b)$.

![A triangle and its incircle](0471_triangle_1.png)

For instance, $r(3,1)=1/2$, $r(6,2)=1$ and $r(12,3)=2$.

![Examples of inscribed triangles](0471_triangle_2.png)

Define $G(n)=\sum_{a=3}^n\sum_{b=1}^{\lfloor(a-1)/2\rfloor}r(a,b)$. To ten significant digits, $G(10)=20.59722222$ and $G(100)=19223.60980$.

Find $G(10^{11})$ in scientific notation with ten significant digits and a lowercase e. For example, $G(10)$ would be written as 2.059722222e1.

[Project Euler #471](https://projecteuler.net/problem=471)
