## Lattice Points in Lattice Cubes

A lattice cube has integer coordinates at all eight vertices. Let $C(n)$ count distinct such cubes contained in $[0,n]^3$. Two cubes differ if their sets of vertices differ. For $n=1,2,4,5,10,50$ the counts are respectively $1,9,100,229,4469,8154671$.

The cube with vertices in $\{0,3\}^3$ contains $64$ lattice points, including $56$ on its surface and eight inside. Another cube with the same side length $3$ has vertices $(0,2,2),(1,4,4),(2,0,3),(2,3,0),(3,2,5),(3,5,2),(4,1,1),(5,3,3)$. It contains only $40$ lattice points, with $20$ on the surface and $20$ inside.

Let $S(n)$ sum the number of lattice points in each of the cubes counted by $C(n)$, including boundaries. At $n=1,2,4,5,10,50$ the sums are $8,91,1878,5832,387003,29948928129$. Find $S(5000)\bmod 10^9$.

[Project Euler #579](https://projecteuler.net/problem=579)
