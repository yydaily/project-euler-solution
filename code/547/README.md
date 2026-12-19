## Distance of Random Points Within Hollow Square Laminae

The expected distance between two independent uniform points in a unit square is about $0.521405$, and in a $2$ by $3$ rectangle about $1.317067$. From a square of $n$ by $n$ unit cells, $n\ge3$, remove an interior rectangle of $x$ by $y$ cells with $1\le x,y\le n-2$, leaving at least one cell along every outer edge.

![One lamina of size three](0547-holes-1.png)

![Nine laminae of size four](0547-holes-2.png)

There is one shape at $n=3$ and nine at $n=4$, counting reflections and rotations separately. Sum the expected distances between two uniform points in the remaining grey region over all such choices to obtain $S(n)$. Given $S(3)=1.6514$ and $S(4)=19.6564$ to four decimal places, find $S(40)$ to four decimal places.

[Project Euler #547](https://projecteuler.net/problem=547)
