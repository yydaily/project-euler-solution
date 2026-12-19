## Look and Say Sequence

The look-and-say sequence begins $1,11,21,1211,111221,312211,13112221,1113213211,\ldots$. To obtain each next term, read the runs of equal consecutive digits aloud, writing the run length followed by the digit. For instance 1 is one one, 11 is two ones, 21 is one two and one one, and 111221 is three ones, two twos and one one.

Let $A(n),B(n),C(n)$ count the ones, twos and threes in the $n$th term. At $n=40$ the output is 31254,20259,11625. For $n=10^{12}$ give the three counts modulo $2^{30}$ in the same comma-separated format.

[Project Euler #419](https://projecteuler.net/problem=419)
