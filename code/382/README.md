## Generating Polygons

A polygon is a simple closed chain of at least three straight sides. A set of positive lengths generates a polygon when its elements can be used exactly once each as the side lengths, with no additional sides.

For instance, $\{3,4,5\}$ and $\{6,9,11,24\}$ work, whereas $\{1,2,3\}$ and $\{2,3,4,9\}$ do not.

Start with $s_1=1,s_2=2,s_3=3$ and set $s_n=s_{n-1}+s_{n-3}$ for $n>3$. Write $U_n=\{s_1,\ldots,s_n\}$, so $U_{10}=\{1,2,3,4,6,9,13,19,28,41\}$.

Count each subset of $U_n$ able to generate a polygon once, and call the count $f(n)$. Given $f(5)=7$, $f(10)=501$ and $f(25)=18635853$, find the last nine digits of $f(10^{18})$.

[Project Euler #382](https://projecteuler.net/problem=382)
