## Bézier Curves

Four control points $P_0,P_1,P_2,P_3$ define a cubic Bézier curve. For each $0\le t\le1$, let $I(A,B)=(1-t)A+tB$, the point a fraction $t$ along the segment from $A$ to $B$.

![Construction of a cubic Bézier curve](0363_bezier.png)

Construct $Q_i=I(P_i,P_{i+1})$ for $i=0,1,2$, then $R_i=I(Q_i,Q_{i+1})$ for $i=0,1$, and finally $B=I(R_0,R_1)$. Use the same $t$ throughout. As $t$ varies, $B$ traces a curve tangent to $P_0P_1$ at its start and $P_2P_3$ at its end.

Approximate a quarter of the unit circle with the control points $(1,0),(1,v),(v,1),(0,1)$. Choose $v>0$ so that the curve and the two radii from the origin to its endpoints enclose area $\pi/4$.

If the arc length is $L$, find the percentage difference $100(L-\pi/2)/(\pi/2)$, rounded to ten decimal places.

[Project Euler #363](https://projecteuler.net/problem=363)
