## Young's Game A

A Young diagram consists of left-aligned rows of cells whose lengths never increase from top to bottom.

![Two Young diagrams](0922_youngs_game_diagrams.png)

Each diagram starts with one token in its upper left corner. Right and Down alternate, beginning with Right. On each turn move one token any positive number of squares within its diagram, to the right for Right or down for Down. A player with no move loses.

A staircase $(a,b,k)$ has $k$ steps, each $a$ cells high and $b$ cells wide. The examples are $(1,1,4),(5,1,1),(3,3,2),(2,4,3)$.

![Four staircases](0922_youngs_game_staircases.png)

Let $R(m,w)$ count ordered lists of $m$ staircases, each with $a+b+k\le w$, on which Right can force a win. The figure shows $R(2,4)=7$.

![Seven winning pairs](0922_youngs_game_example.png)

Given $R(3,9)=314104$, compute $R(8,64)$ modulo $10^9+7$.

[Project Euler #922](https://projecteuler.net/problem=922)
