## de Bruijn's Combination Lock

On a keypad with $k\le10$ digits, each consecutive group of $n$ key presses is a combination. Write $C(k,n)$ for the lexicographically first among shortest strings containing every length-$n$ combination. For example $C(3,2)=0010211220$.

Set $a_0=0$ and $a_i=(920461a_{i-1}+800217387569)\bmod10^{12}$. Interpret each term as twelve digits, padding on the left. Let $p_i$ be its rank among $a_1,\ldots,a_N$ in order of appearance in $C(10,12)$, starting at one.

For $F(N)=\sum_{i=1}^N p_i a_i$, the first value $800217387569$ precedes the second $696996536878$, giving $F(2)=2194210461325$. Also $F(10)=32698850376317$. Find $F(10^7)$ modulo $1234567891$.

[Project Euler #941](https://projecteuler.net/problem=941)
