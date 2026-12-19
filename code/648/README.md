## Skipping Squares

Start at $s=0$. Repeatedly add $1$ with probability $\rho\in[0,1]$ or $2$ otherwise, stopping upon reaching a square or exceeding $10^{18}$. For example the sequence $0,2,3,5,7,9$ skips the squares $1,4$ before stopping at $9$.

Write the expected number of skipped squares as $f(\rho)=\sum_{k\ge0}a_k\rho^k$. We have $a_0=1,a_1=0,a_5=-18,a_{10}=45176$. Put $F(n)=\sum_{k=0}^n a_k$. Given $F(10)=53964$ and $F(50)\equiv842418857\pmod{10^9}$, compute $F(1000)$ modulo $10^9$.

[Project Euler #648](https://projecteuler.net/problem=648)
