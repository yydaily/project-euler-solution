## Another Frog Jumping

A frog starts by landing on stone 0 among stones $0,\ldots,n$ and thereafter jumps to neighbouring stones only. Stone $i<n$ must receive exactly $k+i$ visits, with no constraint on stone $n$ or the stopping point. For $n=3,k=2$ a possible path is $0,1,0,1,2,3,2,1,2,3,2$. Let $J(n,k)$ count such paths. Given $J(3,2)=17,J(6,1)=1320,J(6,5)=16793280$, find $\sum_{s=0}^4 J(500,10^s)$ modulo $987898789$.

[Project Euler #992](https://projecteuler.net/problem=992)
