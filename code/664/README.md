## An Infinite Game

Each square of an infinite checkerboard can hold any number of tokens. Choose a token with a nonempty orthogonal neighbour, discard one token from such a neighbour, then move the chosen token to any orthogonally adjacent square, even an occupied one.

![Moves](0664_moves.gif)

Initially every square left of a dividing line has one token and the right side is empty. With finitely many moves a token can go four squares beyond the line but no farther.

![Initial positions](0664_starting_0.png)

Now each square in the $d$th column to the left starts with $d^n$ tokens. The case $n=1$ is shown here.

![Linear supplies](0664_starting_1.png)

Let $F(n)$ be the greatest attainable distance beyond the line. Given $F(0)=4,F(1)=6,F(2)=9,F(3)=13,F(11)=58,F(123)=1173$, find $F(1234567)$.

[Project Euler #664](https://projecteuler.net/problem=664)
