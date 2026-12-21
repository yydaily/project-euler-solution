## L-expressions II

An L-expression is a natural number, $A$, $Z$, $S$, or an application $u(v)$ of two L-expressions. The reductions are $A(x)\to x+1$ for a number $x$, $Z(u)(v)\to v$, and $S(u)(v)(w)\to v(u(v)(w))$.

For example $S(Z)(A)(0)$ gives one, and $S(S)(S(S))(S(Z))(A)(0)$ gives six.

Set $C_0=Z$, $C_i=S(C_{i-1})$ and $D_i=C_i(S)(S)$. Define $F(a,b,c,d,e)$ by reducing $D_a(D_b)(D_c)(C_d)(A)(e)$. The result is finite and independent of reduction order. Find the last nine digits of $F(12,345678,9012345,678,90)$.

[Project Euler #910](https://projecteuler.net/problem=910)
