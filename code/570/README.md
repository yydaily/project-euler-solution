## Snowflakes

Start with one equilateral triangle at order $1$. To increase the order by one, superimpose on each equilateral triangle of the previous snowflake a copy of the same size rotated through $180^\circ$ about its centre.

![The first four snowflakes](0570-snowflakes.png)

Blue, red and yellow indicate regions one, two and three layers thick, respectively, with further colours for thicker regions. Let $A(n)$ and $B(n)$ count the triangles exactly one and three layers thick in order $n$. Define $G(n)=\gcd(A(n),B(n))$.

We have $A(3)=30$, $B(3)=6$, $G(3)=6$ and $A(11)=3027630$, $B(11)=19862070$, $G(11)=30$. Also $G(500)=186$ and $\sum_{n=3}^{500}G(n)=5124$. Find $\sum_{n=3}^{10^7}G(n)$.

[Project Euler #570](https://projecteuler.net/problem=570)
