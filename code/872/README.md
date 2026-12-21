## Recursive Tree

Start with the single vertex $1$. To build $T_n$ from $T_{n-1}$, follow the highest-labelled child at each step from the root to a leaf. Cut the edges of this path and make its vertices children of the new root $n$. The path used to form $T_7$ is red.

![Trees 6 and 7](0872_tree.png)

Write $f(n,k)$ for the sum of labels from the root to $k$, both included. For example $f(6,1)=6+5+1=12$ and $f(10,3)=29$. Find $f(10^{17},9^{17})$.

[Project Euler #872](https://projecteuler.net/problem=872)
