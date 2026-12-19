## Power Sets of Power Sets

Let $P(n)=\{1,\ldots,n\}$, let $Q(n)$ consist of all nonempty subsets of $P(n)$, and let $R(n)$ consist of all nonempty subsets of $Q(n)$. Given $X\in R(n)$, make a graph with one vertex for each member of $X$, joining vertices when their sets intersect.

For example $X=\{\{1\},\{1,2,3\},\{3\},\{5,6\},\{6,7\}\}$ gives a graph with two connected components.

![Intersection graph](0553-power-sets.gif)

Let $C(n,k)$ count the choices of $X$ with exactly $k$ connected components. Given $C(2,1)=6$, $C(3,1)=111$, $C(4,2)=486$ and $C(100,10)\bmod1000000007=728209718$, find $C(10000,10)\bmod1000000007$.

[Project Euler #553](https://projecteuler.net/problem=553)
