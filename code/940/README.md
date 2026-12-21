## Two-Dimensional Recurrence

Let $f_0=0$, $f_1=1$, $f_{i+1}=f_i+f_{i-1}$. A function $A$ is determined by $A(0,0)=0$, $A(0,1)=1$ and the rules

- $A(m+1,n)=A(m,n+1)+A(m,n)$,
- $A(m+1,n+1)=2A(m+1,n)+A(m,n)$.

Define $S(k)=\sum_{i=2}^k\sum_{j=2}^k A(f_i,f_j)$. The examples are $S(3)=2+5+7+16=30$ and $S(5)=10396$. Compute $S(50)$ modulo $1123581313$.

[Project Euler #940](https://projecteuler.net/problem=940)
