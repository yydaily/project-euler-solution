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
    total = Fraction(0)
    for d in range(1, n+1):
        # Update only subsets with maximum d. Earlier subsets remain valid.
        for k in range(1, d+1):
            for rest in combinations(range(1, d), k-1):
                add_game(rest+(d,), sums[k])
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
