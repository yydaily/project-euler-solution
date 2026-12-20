## Randomly Decaying Sequence

Start with a fixed real number $X_0=c$. At each step $n>0$ independently draw $U_n$ uniformly from $[0,1]$ and set $X_n=U_n X_{n-1}$. Choosing $\log_{10}c\approx46.27$ gives a 25 percent chance of $X_{100}<1$.

Now choose $c$ so that $\Pr(X_{10\,000\,000}<1)=0.25$. Determine $\log_{10}c$ to two decimal places.

[Project Euler #697](https://projecteuler.net/problem=697)
