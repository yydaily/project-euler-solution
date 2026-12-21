## Amoebas in a 2D Grid

On a grid with four cyclic rows and infinitely many columns, start with one amoeba at $(0,0)$. A division at $(x,y)$ replaces it with two at $(x+1,y)$ and $(x+1,(y+1)\bmod4)$, only if both destinations are vacant.

![Ordinary division](0762_table_a.png)
![Wraparound division](0762_table_b.png)

Count distinct final arrangements $C(N)$ of the $N+1$ amoebas after $N$ divisions, ignoring the order of moves. Given $C(2)=2$, $C(10)=1301$, $C(20)=5895236$ and $C(100)\equiv125923036\pmod{10^9}$, find the last nine digits of $C(100000)$.

[Project Euler #762](https://projecteuler.net/problem=762)
