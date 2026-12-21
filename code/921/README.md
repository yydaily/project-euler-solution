## Golden Recurrence

Starting from $a_0=(1+\sqrt5)/2$, iterate $a_{n+1}=a_n(a_n^4+10a_n^2+5)/(5a_n^4+10a_n^2+1)$.

Write $a_n=(p_n\sqrt5+1)/q_n$ with positive integers $p_n,q_n$. Set $s(n)=p_n^5+q_n^5$, so $s(0)=33$. For Fibonacci numbers $F_1=F_2=1$, $F_{i+2}=F_{i+1}+F_i$, define $S(m)=\sum_{i=2}^m s(F_i)$. Compute $S(1618034)$ modulo $398874989$.

[Project Euler #921](https://projecteuler.net/problem=921)
