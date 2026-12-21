## Left vs Right

A nonempty word consists of L and R. Left deletes a nonempty prefix and Right deletes a nonempty suffix, always leaving at least one letter. Turns alternate until one letter remains. L means Left wins and R means Right wins.

Let $F(n)$ count length-$n$ words on which either player wins by moving first under optimal play. Given $F(3)=4$ and $F(8)=181$, compute $F(60)$.

[Project Euler #948](https://projecteuler.net/problem=948)
