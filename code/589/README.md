## Poohsticks Marathon

Christopher Robin and Pooh Bear extend their game of Poohsticks by retrieving each stick as it comes out from under a bridge and immediately taking it back upstream for another trip. They initially release both together. The game ends when a stick emerges strictly before the other while completing one more trip, thus lapping its opponent.

Each trip lasts an independently uniform integer number of seconds between $n$ and $m$ inclusive. Retrieval and relaunch take five seconds. The duration is measured from the original release until the winning stick emerges. Let its expectation be $E(m,n)$. For instance, $E(60,30)$ rounds to $1036.15$ seconds.

Define $S(k)=\sum_{m=2}^k\sum_{n=1}^{m-1}E(m,n)$. We have $S(5)=7722.82$ rounded to two decimal places. Find $S(100)$ to two decimal places.

[Project Euler #589](https://projecteuler.net/problem=589)
