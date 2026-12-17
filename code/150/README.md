## Sub-triangle Sums

In a triangular array of positive and negative integers, we wish to find a sub-triangle such that the sum of the numbers it contains is the smallest possible.

In the example below, it can be easily verified that the marked triangle satisfies this condition having a sum of −42.

![A sub-triangle with minimum sum −42](https://projecteuler.net/resources/images/0150.gif)

We wish to make such a triangular array with one thousand rows, so we generate 500500 pseudo-random numbers $s_k$ in the range $\pm 2^{19}$, using a type of random number generator (known as a Linear Congruential Generator) as follows:

$$
\begin{aligned}
&t:=0\\
&\text{for } k=1 \text{ up to } k=500500\text{:}\\
&\quad t:=(615949*t+797807)\text{ modulo }2^{20}\\
&\quad s_k:=t-2^{19}
\end{aligned}
$$

Thus: $s_1$ = 273519, $s_2$ = −153582, $s_3$ = 450905 etc

Our triangular array is then formed using the pseudo-random numbers thus:

$$
\begin{gathered}
s_1\\
s_2\quad s_3\\
s_4\quad s_5\quad s_6\\
s_7\quad s_8\quad s_9\quad s_{10}\\
\ldots
\end{gathered}
$$

Sub-triangles can start at any element of the array and extend down as far as we like (taking-in the two elements directly below it from the next row, the three elements directly below from the row after that, and so on).

The "sum of a sub-triangle" is defined as the sum of all the elements it contains.

Find the smallest possible sub-triangle sum.
