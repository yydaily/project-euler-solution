## Lights Out

In a $w\times h$ grid each cell is on or off. Pressing a cell toggles it and every edge-neighbour. The diagram shows the effect at a corner, at the edge and in the centre when all lights start on.

![Three possible moves](0707_LightsOutPic.jpg)

An initial configuration is solvable if a sequence of presses turns all lights off. Let $F(w,h)$ count the solvable configurations. We know $F(1,2)=2$, $F(3,3)=512$, $F(4,4)=4096$ and $F(7,11)\equiv270016253\pmod{1\,000\,000\,007}$.

Let $f_1=f_2=1$, $f_k=f_{k-1}+f_{k-2}$ for $k\ge3$, and $S(w,n)=\sum_{k=1}^n F(w,f_k)$. We have $S(3,3)=32$, $S(4,5)=1052960$ and $S(5,7)\equiv346547294\pmod{1\,000\,000\,007}$. Find $S(199,199)$ modulo the same prime.

[Project Euler #707](https://projecteuler.net/problem=707)
