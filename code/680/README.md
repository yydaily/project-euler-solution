## Yarra Gnisrever

For positive $N,K$, initialize $A[i]=i$ for $0\le i<N$. Let $F_1=F_2=1$ and $F_j=F_{j-1}+F_{j-2}$ thereafter. For $j=1,\dots,K$, reverse the inclusive interval whose endpoints are $F_{2j-1}\bmod N$ and $F_{2j}\bmod N$. Define $R(N,K)=\sum_{i=0}^{N-1}iA[i]$ on the resulting array.

For $N=5,K=4$ the endpoint pairs are $(1,1),(2,3),(0,3),(3,1)$. The successive arrays are $(0,1,2,3,4)$, $(0,1,3,2,4)$, $(2,3,1,0,4)$ and $(2,0,1,3,4)$, giving $27$. Also $R(100,100)=246597$ and $R(10^4,10^4)=249275481640$. Compute $R(10^{18},10^6)$ modulo $10^9$.

[Project Euler #680](https://projecteuler.net/problem=680)
