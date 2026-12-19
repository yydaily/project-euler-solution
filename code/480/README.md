## The Last Question

Use the letters in the following string to build nonempty words of length at most 15. A letter may occur no more often than it does in the string.

`thereisasyetinsufficientdataforameaningfulanswer`

Sort the distinct words lexicographically and number them from 1. Here are selected entries.

| Position | Word |
| ---: | --- |
| 1 | `a` |
| 2 | `aa` |
| 3 | `aaa` |
| 4 | `aaaa` |
| 5 | `aaaaa` |
| 6 | `aaaaaa` |
| 7 | `aaaaaac` |
| 8 | `aaaaaacd` |
| 9 | `aaaaaacde` |
| 10 | `aaaaaacdee` |
| 11 | `aaaaaacdeee` |
| 12 | `aaaaaacdeeee` |
| 13 | `aaaaaacdeeeee` |
| 14 | `aaaaaacdeeeeee` |
| 15 | `aaaaaacdeeeeeef` |
| 16 | `aaaaaacdeeeeeeg` |
| 17 | `aaaaaacdeeeeeeh` |
| … | … |
| 28 | `aaaaaacdeeeeeey` |
| 29 | `aaaaaacdeeeeef` |
| 30 | `aaaaaacdeeeeefe` |
| … | … |
| 115246685191495242 | `euleoywuttttsss` |
| 115246685191495243 | `euler` |
| 115246685191495244 | `eulera` |
| … | … |
| 525069350231428029 | `ywuuttttssssrrr` |

Let $P(w)$ be the position of $w$ and $W(p)$ the word at position $p$. Thus $P(W(p))=p$ and $W(P(w))=w$. For example, the pairs at positions 10 and 115246685191495243 in the table give both directions of the mapping.

Evaluate `W(P(legionary) + P(calorimeters) - P(annihilate) + P(orchestrated) - P(fluttering))`.

Write only lowercase letters, without spaces or punctuation.

[Project Euler #480](https://projecteuler.net/problem=480)
