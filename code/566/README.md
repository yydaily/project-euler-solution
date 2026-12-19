## Cake Icing Puzzle

Adam flips a sector of his birthday cake upside down, then rotates the cake counterclockwise by that sector's angle to bring the adjacent sector into position. With a fixed angle of $60^\circ$ all icing faces up again after twelve flips. In fact, repeating any fixed angle, even an irrational one, eventually brings all icing back to the top.

Now use angles $x=360^\circ/a$, $y=360^\circ/b$ and $z=360^\circ/\sqrt c$, repeating them in that order. For $(a,b,c)=(9,10,11)$ it takes $60$ flips.

![Icing after successive flips](0566-cakeicingpuzzle.gif)

Write $F(a,b,c)$ for the least positive number of flips to restore all icing and $G(n)=\sum_{9\le a<b<c\le n}F(a,b,c)$ over integer triples.

We have $F(9,10,11)=60$, $F(10,14,16)=506$, $F(15,16,17)=785232$, and $G(11)=60$, $G(14)=58020$, $G(17)=1269260$. Find $G(53)$.

[Project Euler #566](https://projecteuler.net/problem=566)
