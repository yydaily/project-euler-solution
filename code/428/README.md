## Necklace of Circles

Take collinear points $W,X,Y,Z$ in that order with successive positive distances $a,b,c$, so $|WZ|=a+b+c$. Draw the inner circle on diameter $XY$ and the outer circle on diameter $WZ$.

Call $(a,b,c)$ a necklace triplet if at least three distinct circles with disjoint interiors can form a closed chain in the gap. Each must touch the inner and outer circles as well as its two neighbours, including the contact between the last and first circles.

![Examples of circle necklaces](0428_necklace.png)

Both $(5,5,5)$ and $(4,3,21)$ qualify, while $(2,2,5)$ does not. Let $T(n)$ count ordered necklace triplets of positive integers with $b\le n$. Given $T(1)=9$, $T(20)=732$ and $T(3000)=438106$, find $T(1000000000)$.

[Project Euler #428](https://projecteuler.net/problem=428)
