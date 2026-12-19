## Subsequence of Thue-Morse Sequence

The **Thue-Morse sequence** starts with $T_0=0$. Each term $T_n$ generates a pair of bits, $T_{2n}=T_n$ and $T_{2n+1}=1-T_n$. Its opening digits are

$01101001\mathbf{10010}1101001011001101001\ldots$

List in increasing order, without repetitions, the nonnegative integers whose standard binary representations occur as contiguous blocks in this sequence. Call the resulting list $A_0,A_1,\ldots$.

For example, $18=(10010)_2$ occurs from $T_8$ through $T_{12}$, whereas $14=(1110)_2$ never occurs. The list begins as follows.

| $n$ | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | 11 | 12 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| $A_n$ | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 9 | 10 | 11 | 12 | 13 | 18 |

Two further examples are $A_{100}=3251$ and $A_{1000}=80852364498$.

Find the final nine decimal digits of $\sum_{k=1}^{18} A_{10^k}$.

[Project Euler #361](https://projecteuler.net/problem=361)
