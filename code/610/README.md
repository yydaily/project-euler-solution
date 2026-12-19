## Roman Numerals II

A generator independently chooses from I, V, X, L, C, D, M and #. Each letter has probability $14\%$ and # has probability $2\%$. Append letters from left to right, stopping at the first # without writing it. Discard any letter that would leave a nonempty string that is not a valid minimal Roman numeral, then keep drawing.

Use the [Roman numeral rules](https://projecteuler.net/about=roman_numerals) of Problem 89. For instance, XLIX is the unique minimal form of $49$. IL is invalid, and XXXXIX is valid but not minimal. There is no limit on leading M symbols, so every positive integer is representable.

Find the expected final value, treating the empty string as zero. Give the result to eight decimal places.

[Project Euler #610](https://projecteuler.net/problem=610)
