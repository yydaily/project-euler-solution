## Nontransitive Sets of Dice

Consider three six-sided dice with these faces.

* $A=(1,4,4,4,4,4)$
* $B=(2,2,2,5,5,5)$
* $C=(3,3,3,3,3,6)$

Two players each select one die in turn and roll it. Higher wins and a tie gives neither player a win. The chances that B beats A, C beats B and A beats C are respectively $7/12,7/12,25/36$. Whatever the first player chooses, the second can therefore choose a die with a strict majority chance of winning. Such a set is called nontransitive.

Each face may show any integer from 1 through $N$. Values may repeat on the same die or across dice. Only the multiset of faces matters, and changing the order of the three dice does not give another set.

For $N=7$ there are $9780$ nontransitive sets. How many are there for $N=30$?

[Project Euler #376](https://projecteuler.net/problem=376)
