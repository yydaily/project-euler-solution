## Squares on the Line

Sam and Tom alternately place unit squares on a segment of length $L$. Each placement either puts the midpoints of opposite sides on the segment or places opposite corners on it. Squares may touch but must not overlap. Whoever makes the last move wins.

![Straight and diagonal squares](0644_squareline.png)

Sam can normally win by starting in the middle. Instead, his first orientation is chosen by a fair coin, followed by a uniform choice among possible positions. Both then play optimally. Sam earns $L$ for a win and zero for a loss. Write $e(L)$ for his expected gain. We have $e(2)=2$. For $L=4$ the two winning probabilities are about $0.33333333$ and $0.22654092$, giving $e(4)=1.11974851$.

Let $f(a,b)=\max_{a\le L\le b}e(L)$. We have $f(2,10)=2.61969775$ at $L\approx7.82842712$ and $f(10,20)=5.99374121$. Find $f(200,500)$ rounded to eight decimal places.

[Project Euler #644](https://projecteuler.net/problem=644)
