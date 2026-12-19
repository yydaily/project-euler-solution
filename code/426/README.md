## Box-Ball System

On an infinite line of boxes, each box is either empty or holds one ball. Encode a finite configuration by alternating lengths of occupied and empty runs, starting and ending with occupied boxes. For example $(2,2,2,1,2)$ represents three pairs of balls separated by gaps of two and one.

On each turn move every ball once, processing the original balls from left to right. Each goes to the nearest currently empty box on its right. The example becomes $(2,2,1,2,3)$ after one turn.

![One box-ball turn](0426_baxball1.gif)

Eventually the list of occupied run lengths stops changing. Call it the final state. The example ends with $[1,2,3]$.

![Evolution to stable lengths](0426_baxball2.gif)

Generate $s_0=290797$, $s_{k+1}=s_k^2\bmod 50515093$ and $t_k=(s_k\bmod64)+1$. The initial runs $(t_0,\ldots,t_{10})$ give final lengths $[1,3,10,24,51,75]$.

For $(t_0,\ldots,t_{10000000})$, find the sum of squares of the final lengths. For instance $[1,2,3]$ would yield $1^2+2^2+3^2=14$.

[Project Euler #426](https://projecteuler.net/problem=426)
