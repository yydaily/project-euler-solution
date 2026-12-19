## Beds and Desks

Students numbered $1$ through $n$ each have a bed and a desk. A room or desk accommodates one or two students. Two lists of pairs describe roommates and desk partners respectively, with unlisted students alone. A permutation $\sigma$ assigns student $i$ both the bed and desk previously used by $\sigma(i)$. Every current roommate pair and every desk partnership must remain together.

For $n=4$ the lists $(2,3)$ and $(1,3)(2,4)$ allow only the identity and reversal. At $n=6$ the lists $(1,2)(3,4)(5,6)$ and $(3,6)(4,5)$ allow eight permutations, including $(1,2,5,6,3,4)$ in image notation. At $n=36$ the following lists allow $663552$ permutations.

$(2,13)(4,30)(5,27)(6,16)(10,18)(12,35)(14,19)(15,20)(17,26)(21,32)(22,33)(24,34)(25,28)$

$(1,35)(2,22)(3,36)(4,28)(5,25)(7,18)(9,23)(13,19)(14,33)(15,34)(20,24)(26,29)(27,30)$

For $n=500$, [beds](0673_beds.txt) and [desks](0673_desks.txt) give one comma-separated pair per line. Count the valid permutations modulo $999\,999\,937$.

[Project Euler #673](https://projecteuler.net/problem=673)
