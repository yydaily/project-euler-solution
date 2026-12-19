## Bidirectional Recurrence

Set $M=2^{60}-1$, $x(0)=0$ and $x(1)=1$. For $k\ge1$ define $x(2k)=(3x(k)+2x(\lfloor k/2\rfloor))\bmod 2^{60}$ and $x(2k+1)=(2x(k)+3x(\lfloor k/2\rfloor))\bmod 2^{60}$.

For $k\ge n$ take $y_n(k)=x(k)$, otherwise take $y_n(k)=M-\max(y_n(2k),y_n(2k+1))$. Define $A(n)=y_n(1)$. The first values include $x(2)=3$, $x(3)=2$, $x(4)=11$. Also $y_4(4)=11$, $y_4(3)=2^{60}-9$, $y_4(2)=2^{60}-12$, $A(4)=8$, $A(10)=2^{60}-34$, and $A(1000)=101881$. Find $A(10^{12})$.

[Project Euler #505](https://projecteuler.net/problem=505)
