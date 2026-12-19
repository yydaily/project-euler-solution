## Guessing Game

Guess an integer from 1 through $n$. A correct guess ends the game at no extra cost. A guess below the hidden value costs $a$ and a guess above it costs $b$. Define $C(n,a,b)$ to be the smallest worst-case cost.

For $n=5,a=2,b=3$, guess 2 first. If the guess is high, 1 is known at cost 3. If low, guess 4. A high answer now identifies 3 at cost 5, a low answer identifies 5 at cost 4. The worst cost of 5 is optimal.

Other examples are $C(500,\sqrt2,\sqrt3)\approx13.22073197$, $C(20000,5,7)=82$ and $C(2000000,\sqrt5,\sqrt7)\approx49.63755955$.

Let $F_1=F_2=1$ and $F_k=F_{k-1}+F_{k-2}$. Find $\sum_{k=1}^{30}C(10^{12},\sqrt{k},\sqrt{F_k})$ to eight decimal places.

[Project Euler #406](https://projecteuler.net/problem=406)
