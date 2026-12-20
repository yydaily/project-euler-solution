## Even Stevens

Each of $n$ days Even Stevens brings home a new plastic bag. He can leave it empty or choose an even number of the existing outermost bags and put them into the new bag. Each chosen bag may itself contain earlier bags.

With four bags numbered in chronological order there are five packings. All bags may be empty, bag 3 may hold bags 1 and 2, or bag 4 may hold any two among 1, 2 and 3, with all other bags empty. Bag 4 cannot hold all three directly since every bag must have an even number of immediate contents.

Let $f(n)$ count possible packings. Given $f(4)=5$ and $f(8)=1385$, find $f(24680)$ modulo $1\,020\,202\,009$.

[Project Euler #709](https://projecteuler.net/problem=709)
