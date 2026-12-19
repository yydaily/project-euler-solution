## Chromatic Conundrum

Let $F(r,c,n)$ count colourings of an $r$ by $c$ grid from a palette of $n$ colours, with horizontally or vertically adjacent cells different. Diagonal neighbours are unrestricted. For example $F(2,2,3)=18$, $F(2,2,20)=130340$ and $F(3,4,6)=102923670$. Define $S(r,c,n)=\sum_{k=1}^n F(r,c,k)$. Given $S(4,4,15)\bmod(10^9+7)=325951319$, find $S(9,10,1112131415)\bmod(10^9+7)$.

[Project Euler #544](https://projecteuler.net/problem=544)
