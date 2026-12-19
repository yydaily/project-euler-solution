## Maximum Quadrilaterals

For a sequence $S$ of positive integers, choose four distinct indices and form a quadrilateral with those side lengths. Define $f(S)$ as the perimeter of a quadrilateral of maximum area, breaking area ties by larger perimeter. For $S=(8,9,14,9,27)$, an isosceles trapezium with parallel sides $14,27$ and legs $9,9$ maximizes area at $127.611470879\ldots$, so $f(S)=59$.

Let $B(k)$ count the set bits of $k$, and $u_n=2^{B(3n)}+3^{B(2n)}+B(n+1)$. For example $B(6)=B(10)=2$, $B(15)=4$ and $u_5=27$. Let $U_n=(u_1,\ldots,u_n)$, so $U_{10}=(8,9,14,9,27,16,36,9,27,28)$. Given $f(U_5)=59$, $f(U_{10})=118$, $f(U_{150})=3223$ and $\sum_{n=4}^{150}f(U_n)=234761$, find $\sum_{n=4}^{3000000}f(U_n)$.

[Project Euler #538](https://projecteuler.net/problem=538)
