## Nested Square Roots

For positive integers $x,y,z$, with neither $y$ nor $z$ a square, consider $\sqrt{x+\sqrt y+\sqrt z}$. Some of these numbers can be denested into a signed sum $\sum_{i=1}^k s_i\sqrt{a_i}$, with positive integers $k,a_i$ and $s_i\in\{-1,1\}$. Squares among the $a_i$ are allowed. For example,

$\sqrt{3+\sqrt2+\sqrt2}=\sqrt2+1$,

$\sqrt{8+\sqrt{15}+\sqrt{15}}=\sqrt5+\sqrt3$,

$\sqrt{20+\sqrt{96}+\sqrt{12}}=3+\sqrt6+\sqrt3-\sqrt2$,

$\sqrt{28+\sqrt{160}+\sqrt{108}}=\sqrt{15}+\sqrt6+\sqrt5-\sqrt2$.

Let $F(n)$ count the distinct denestable values with $x\le n$. For example, the inner pairs $(3,27),(12,12),(27,3)$ at $x=7$ all give $2+\sqrt3$ and count only once.

We have $F(10)=17$, $F(15)=46$, $F(20)=86$, $F(30)=213$, $F(100)=2918$ and $F(5000)=11134074$. Find $F(5000000)$.

[Project Euler #585](https://projecteuler.net/problem=585)
