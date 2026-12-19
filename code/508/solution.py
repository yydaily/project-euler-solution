from functools import lru_cache

MOD = 1_000_000_007
# Four digits contribute u+vi and leave a quotient in base (-4).
DIGITS = [(a-b+2*d, b-2*c+2*d, a+b+c+d)
          for a in range(2) for b in range(2)
          for c in range(2) for d in range(2)]


@lru_cache(None)
def rectangle(x0, x1, y0, y1):
    if x0 == x1 == y0 == y1 == 0:
        return 0
    total = 0
    for u, v, ones in DIGITS:
        a, b = (u-x1+3)//4, (u-x0)//4
        c, d = (v-y1+3)//4, (v-y0)//4
        if a <= b and c <= d:
            total += ones*(b-a+1)*(d-c+1)+rectangle(a, b, c, d)
    return total % MOD


def solve(limit):
    return rectangle(-limit, limit, -limit, limit)


if __name__ == "__main__":
    print(solve(10**15))
