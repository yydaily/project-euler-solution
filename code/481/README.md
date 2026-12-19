## Chef Showdown

Chefs take turns in increasing order of their numbers, starting with 1 and cycling through the survivors. On each turn chef $k$ cooks one dish, which succeeds with known probability $S(k)$. Success requires eliminating one opponent. The sole survivor wins. Everyone maximizes their own winning probability under optimal play, breaking ties by eliminating the opponent whose turn comes earliest.

Write $W_n(k)$ for the probability of a win by chef $k$. Skills $(0.25,0.5,1)$ give $W_3(1)=0.29375$. Now let $F_1=F_2=1$, $F_i=F_{i-1}+F_{i-2}$ and $S(k)=F_k/F_{n+1}$. For seven chefs the win probabilities in order are 0.08965042, 0.20775702, 0.15291406, 0.14554098, 0.15905291, 0.10261412 and 0.14247050.

If $E(n)$ is the expected total number of dishes, $E(7)=42.28176050$. Compute $E(14)$ to eight decimal places.

[Project Euler #481](https://projecteuler.net/problem=481)
