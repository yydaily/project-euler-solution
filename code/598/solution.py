from math import gcd


def solve(n):
    exponents = []
    for p in range(2, n+1):
        if any(p % q == 0 for q in range(2, p)):
            continue
        x, e = n, 0
        while x:
            x //= p
            e += x
        exponents.append(e)

    # Each side of the reduced ratio must fit in the remaining divisor count.
    remaining = 1
    for e in exponents:
        remaining *= e+1
    states = {(1, 1): 1}
    for i, e in enumerate(exponents):
        remaining //= e+1
        limit = 1 + (exponents[i+1] if i+1 < len(exponents) else 0)
        nxt = {}
        for (a, b), ways in states.items():
            for k in range(e+1):
                x, y = a*(k+1), b*(e-k+1)
                g = gcd(x, y)
                x, y = x//g, y//g
                if max(x, y) > remaining:
                    continue
                if not smooth(x, limit) or not smooth(y, limit):
                    continue
                key = min(x, y), max(x, y)
                nxt[key] = nxt.get(key, 0) + ways
        states = nxt
    return (states.get((1, 1), 0) + int(all(e % 2 == 0 for e in exponents)))//2


def smooth(x, limit):
    for p in range(2, limit+1):
        while x % p == 0:
            x //= p
    return x == 1


if __name__ == "__main__":
    print(solve(100))
