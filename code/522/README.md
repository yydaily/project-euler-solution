## Hilbert's Blackout

Hilbert wanted the floors of a finite hotel connected in a directed cycle, so a generator on any floor could power all floors. Instead, each floor sends power to one other floor chosen at random. A floor may receive power from several floors.

![Power flow](0522_hilberts_blackout.png)

In the example, starting at floor one powers the whole hotel, but starting at two or three leaves one without power. Changing floor two to send its power to one instead of three fixes the problem. One rewiring changes the destination of one floor. Let $F(n)$ sum the minimum number of rewirings over all possible arrangements on $n$ floors. Given $F(3)=6$, $F(8)=16276736$ and $F(100)\bmod135707531=84326147$, find $F(12344321)\bmod135707531$.

[Project Euler #522](https://projecteuler.net/problem=522)
