## An Ant on the Move

An ant must go from $A=(0,1)$ to $B=(d,1)$ in the plane, where $d$ is an integer. At each step it moves straight from its current point $(x_0,y_0)$ to any lattice point $(x_1,y_1)$ with $x_1\ge0$ and $y_1\ge1$. Its speed is constant during the step. The speed equals $y_0$ if the two heights coincide, and otherwise it equals $(y_1-y_0)/(\ln y_1-\ln y_0)$.

![Two routes for distance four](0460_ant.jpg)

For $d=4$, the route on the left visits $(1,3)$ and $(3,3)$. Each sloping step has speed $2/\ln3\approx1.8205$ and takes about $1.2283$ time units. The middle step takes $2/3$, so the total is approximately $3.1233$. The route on the right takes about $0.98026+1+0.98026=2.96052$ and is optimal.

Let $F(d)$ denote the shortest travel time. Examples are $F(4)\approx2.960516287$, $F(10)\approx4.668187834$ and $F(100)\approx9.217221972$.

Compute $F(10000)$ rounded to nine digits after the decimal point.

[Project Euler #460](https://projecteuler.net/problem=460)
