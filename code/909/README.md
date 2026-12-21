## L-expressions I

An L-expression is a natural number, $A$, $Z$, $S$, or an application $u(v)$ of two L-expressions. The reductions are $A(x)\to x+1$ for a number $x$, $Z(u)(v)\to v$, and $S(u)(v)(w)\to v(u(v)(w))$.

For example $S(Z)(A)(0)$ gives one, and $S(S)(S(S))(S(Z))(A)(0)$ gives six.

Find the last nine digits of the result of $S(S)(S(S))(S(S))(S(Z))(A)(0)$. The reduction terminates and its result is independent of reduction order.

[Project Euler #909](https://projecteuler.net/problem=909)
