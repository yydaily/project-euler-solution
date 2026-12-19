## Planetary Gears

An internal gear $C$ of circumference $c$ cm surrounds an eccentric gear $S$ of circumference $s$ cm. Four distinct planetary gears with circumferences $p,p,q,q$ cm ($p<q$) each touch both $C$ and $S$, lying between them. Planets may overlap one another. The narrowest gap between $C$ and $S$ must be at least $1$ cm.

The pitch is $1$ cm, so all circumferences are integral tooth counts of at least $5$. All contacts must mesh perfectly: the angular velocity ratios remain constant, and teeth meet the opposite grooves. Let $g(c,s,p,q)$ count the discrete arrangements possible for these sizes. One of the $g(16,5,5,6)=9$ arrangements is shown below.

![Planetary gears](0620_planetary_gears.png)

Let $G(n)$ sum $g(s+p+q,s,p,q)$ over integers $s,p,q$ with $s+p+q\le n$, $s\ge5$ and $5\le p<q$. Given $G(16)=9$ and $G(20)=205$, find $G(500)$.

[Project Euler #620](https://projecteuler.net/problem=620)
