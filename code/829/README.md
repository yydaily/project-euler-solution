## Integral Fusion

For $n>1$ build an ordered tree $T(n)$. A prime is a leaf. For a composite, choose $ab=n$ with $a\le b$ minimizing $b-a$. Attach $T(a)$ on the left and $T(b)$ on the right. Here is the tree for 20.

![Factor tree of 20](0829_example1.jpg)

Let $M(n)$ be the smallest integer whose tree has the same ordered shape as the tree for $n!!=n(n-2)(n-4)\cdots$. For example, $9!!=945$ and $M(9)=72$.

![Factor trees of 945 and 72](0829_example2.jpg)

Compute $\sum_{n=2}^{31} M(n)$.

[Project Euler #829](https://projecteuler.net/problem=829)
