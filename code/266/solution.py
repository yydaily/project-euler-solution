from math import isqrt, prod


def products(primes):
    values = [1]
    for p in primes:
        values += [p * v for v in values]
    values.sort()
    return values


def solve(limit):
    primes = [p for p in range(2, limit) if all(p % q for q in range(2, isqrt(p) + 1))]
    bound = isqrt(prod(primes))
    left = products(primes[::2])
    right = products(primes[1::2])
    j = len(right) - 1
    best = 1
    for x in left:
        if x > bound:
            break
        while x * right[j] > bound:
            j -= 1
        best = max(best, x * right[j])
    return best


if __name__ == "__main__":
    print(solve(190) % 10**16)
