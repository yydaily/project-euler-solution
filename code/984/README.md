## Knights and Horses

A knight may jump by one square along one axis and two along the other. A Chinese chess horse has the same displacement but its first unit step along the longer axis must be unobstructed.

![Horse moves](0984_KnightHorsesDiag1.jpg)

![Blocked horse moves](0984_KnightHorsesDiag2.jpg)

Count nonempty subsets of an $N\times N$ board connected by knight moves within the subset, with no horse attacking another when all chosen squares are occupied. Given $f(3)=9$, $f(5)=903$, $f(100)=8658918531876$ and $f(10000)\equiv377956308\pmod{10^9+7}$, find $f(10^{18})$ modulo $10^9+7$.

[Project Euler #984](https://projecteuler.net/problem=984)
