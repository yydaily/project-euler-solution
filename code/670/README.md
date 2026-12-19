## Colouring a Strip

Unlimited tiles of sizes $1\times1$, $1\times2$ and $1\times3$ are available in four colours (blue, green, red and yellow). Cover a $2\times n$ rectangle exactly without overlap. No four tile corners may coincide, and tiles sharing an edge segment must differ in colour. Count distinct reflections separately.

Here are a valid example at $n=12$ and an invalid one with four coincident corners.

![Valid strip](0670_strip_acceptable.png)

![Invalid strip](0670_strip_unacceptable.png)

Write $F(n)$ for the number of tilings. We have $F(2)=120$, $F(5)=45876$ and $F(100)\equiv53275818\pmod{1\,000\,004\,321}$. Find $F(10^{16})$ modulo the same number.

[Project Euler #670](https://projecteuler.net/problem=670)
