## Poker hands

[Project Euler 54](https://projecteuler.net/problem=54) asks how many of the 1,000 deals in [the input file](in) Player 1 wins. Each line gives Player 1's five cards followed by Player 2's five cards. Every deal has a winner. The input is a local copy of the [official dataset](https://projecteuler.net/resources/documents/0054_poker.txt).

Each card has a rank (`23456789TJQKA`) and a suit (`CDHS`). Compare hand categories first, then use the ranks in the order below until one player wins. Suits have no ordering.

| Category, strongest first | Ranks to compare, highest first |
| --- | --- |
| Straight flush | Top of the straight. A royal flush is an ace-high straight flush. |
| Four of a kind | Four matching cards, then the remaining card |
| Full house | Three matching cards, then the pair |
| Flush | All five ranks in descending order |
| Straight | Top of the straight. A-2-3-4-5 is five-high. |
| Three of a kind | Three matching cards, then the two remaining cards |
| Two pairs | Higher pair, lower pair, then the remaining card |
| One pair | Pair, then the three remaining cards |
| High card | All five ranks in descending order |

For example, `4D 6S 9H QH QC` beats `3D 6D 7H QD QS`. Both players have a pair of queens, so the nine beats the seven.

Run any solution from this directory or the repository root. Each reads the bundled input and prints the number of wins.
