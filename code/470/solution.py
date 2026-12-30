from fractions import Fraction
from itertools import combinations
from math import comb


def add_game(faces, sums):
    k = len(faces)
    sums[0] += faces[-1]  # Free rolls give the maximum face.
    num, den = 0, 1
    for t in range(1, len(sums)):
        gain = 0
        for x in reversed(faces):
            if x*den <= num:
                break
            gain += x*den-num
        den *= k
        m = gain//den
        if not m:
            break
        # Sum the improvement over all positive integer costs below the gain.
        sums[t] += m*gain - (m*(m+1)//2)*den
        num = k*num + gain


def solve(n):
    sums = [[0]*(n+1) for _ in range(n+1)]
    recent = [[0]*(n+1) for _ in range(n+1)]
    total = Fraction(0)
    for d in range(1, n+1):
        # Shift the subsets with maximum d-1 up one. Only entries 0 and 1 change.
        for k in range(1, d):
            count = comb(d-2, k-1)
            recent[k][0] += count
            recent[k][1] += count*(d-1)*(k+1)//2
        if d == 1:
            add_game((1,), recent[1])
        for k in range(2, d+1):
            for rest in combinations(range(2, d), k-2):
                add_game((1,)+rest+(d,), recent[k])
        for k in range(1, d+1):
            for t in range(n+1):
                sums[k][t] += recent[k][t]
        if d < 4:
            continue
        visits = Fraction(0)
        for k in range(1, d+1):
            visits += Fraction(1, comb(d-1, k-1))
            rewards = sum(Fraction(v, k**t) for t, v in enumerate(sums[k]) if v)
            total += visits*rewards
    return total


if __name__ == "__main__":
    print(round(solve(20)))
