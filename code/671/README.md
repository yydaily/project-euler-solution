## Colouring a Loop

Flexible tiles of sizes $1\times1$, $1\times2$ and $1\times3$ come in $k$ colours, with unlimited supply. Tile a loop of width $2$ and circumference $n$ without gaps or overlaps. Four corners cannot share a point, and adjacent tiles must have different colours. Here are a valid and an invalid example with $n=23$ and four colours.

![Valid loop](0671_loop_acceptable.png)

![Invalid loop](0671_loop_unacceptable.png)

Let $F_k(n)$ count tilings of the loop. Colours may be unused. Distinct reflections are counted separately. For example $F_4(3)=104$, $F_5(7)=3327300$ and $F_6(101)\equiv75309980\pmod{1\,000\,004\,321}$. Compute $F_{10}(10\,004\,003\,002\,001)$ modulo the same number.

[Project Euler #671](https://projecteuler.net/problem=671)
