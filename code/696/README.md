## Mahjong

Mahjong tiles come in $s$ suits, each numbered from $1$ to $n$, with four indistinguishable copies of every suit and number. Ignore bonus tiles. A winning collection of $3t+2$ tiles splits into $t$ triples and one pair of identical tiles. A triple may be three identical tiles (a pung) or three consecutive numbers of the same suit (a chow).

Here is a winning collection with $n=9,s=3,t=4$, arranged into two chows, two pungs and a pair.

![First grouping](0696_mahjong_1.png)

The same tiles arranged differently still count only once.

![Second grouping](0696_mahjong_2.png)

Let $w(n,s,t)$ count distinct winning collections. We have $w(4,1,1)=20$ (12 with a pung and 8 with a chow), $w(9,1,4)=13259$, $w(9,3,4)=5237550$ and $w(1000,1000,5)\equiv107662178\pmod{1\,000\,000\,007}$. Compute $w(10^8,10^8,30)$ modulo the same prime.

[Project Euler #696](https://projecteuler.net/problem=696)
