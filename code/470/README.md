## Super Ramvok

In Ramvok a player chooses a turn limit $t$ before play and pays $ct$ in advance. If $t=0$ there are no rolls and no prize. Otherwise the player rolls a fair die on each turn. The current roll may be accepted as the prize, ending the game, or discarded to continue. The last roll must be accepted. When $c=0$ the player may choose unlimited turns for free. Assume the player can afford any entry cost.

For a fair die with faces $1,\ldots,d$, let $R(d,c)$ be the best expected net profit. For example, $R(4,0.2)=2.65$.

Super Ramvok consists of repeated games with a changing die. After each game roll the die once to select a face. If its number is visible, erase it. If it is blank, restore its original number. During an ordinary game blank outcomes are rerolled until a number appears. The player knows which numbers are visible at all times. Play ends when all faces are blank.

Let $S(d,c)$ be the best expected total profit from a fully visible fair $d$-sided die. For example, $S(6,1)=208.3$.

Define $F(n)=\sum_{d=4}^n\sum_{c=0}^n S(d,c)$. Compute $F(20)$ rounded to the nearest integer.

[Project Euler #470](https://projecteuler.net/problem=470)
