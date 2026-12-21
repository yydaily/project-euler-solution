from functools import lru_cache


@lru_cache(None)
def odd_mertens(n):
    # Sum of mu(d) over odd d <= n, by divisor inversion on odd integers.
    total, i = 1, 3
    while i <= n:
        q = n // i
        end = n // q
        total -= ((end+1)//2 - i//2) * odd_mertens(q)
        i = end + 1
    return total if n else 0


def count(limit, kind):
    total, i = 0, 1
    while i <= limit:
        q = limit // i
        end = limit // q
        t = q if kind == 1 else (q+1)//2 if kind == 2 else (q-1)//2
        total += (odd_mertens(end) - odd_mertens(i-1)) * (t*t//4)
        i = end + 1
    return total


def solve(n):
    return sum(count(n*g//4 + 1, g) for g in (1, 2, 4))


if __name__ == "__main__":
    print(solve(100000000))
