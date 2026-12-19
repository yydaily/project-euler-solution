## McCarthy 91 Function

McCarthy's 91 function returns $n-10$ for $n>100$ and otherwise calls itself twice on $n+11$. More generally, for $n\ge0$ let $M_{m,k,s}(n)=n-s$ if $n>m$ and $M_{m,k,s}(n)=M_{m,k,s}(M_{m,k,s}(n+k))$ otherwise. Thus $M_{91}=M_{100,11,10}$.

Let $F_{m,k,s}$ be the set of natural numbers fixed by this function and let $SF(m,k,s)$ be their sum. For instance $F_{100,11,10}=\{91\}$. Define $S(p,m)=\sum_{1\le s<k\le p}SF(m,k,s)$. Given $S(10,10)=225$ and $S(1000,1000)=208724467$, find $S(10^6,10^6)$.

[Project Euler #555](https://projecteuler.net/problem=555)
