## Saving Paper

Let $g(n)$ be the greatest paper saving when $n$ unit cubes are wrapped together with the paper touching the entire exposed surface, compared with wrapping each cube separately. The optimal ten-cube shape below uses 30 units, saving 30. A $3\times3\times2$ box saves 66 for 18 cubes.

![Ten cubes](0775_wrapping_cubes.png)

For $G(N)=\sum_{n=1}^N g(n)$, we have $G(18)=530$ and $G(10^6)\equiv951640919\pmod{10^9+7}$. Find $G(10^{16})$ modulo $10^9+7$.

[Project Euler #775](https://projecteuler.net/problem=775)
