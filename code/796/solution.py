from fractions import Fraction
from math import comb


def solve():
    weights = [0]*541
    for s in range(5):
        for r in range(14):
            for d in range(11):
                if s+r+d == 0:
                    continue
                union = 540-(10-d)*((4-s)*(13-r)+2)
                ways = comb(4, s)*comb(13, r)*comb(10, d)
                weights[union] += ways if (s+r+d)%2 else -ways
    mean = sum(Fraction(541*w, u+1) for u, w in enumerate(weights))
    return f"{float(mean):.8f}"


if __name__ == "__main__":
    print(solve())
