from math import isqrt


def primes_between(low, high):
    composite = bytearray(high + 1)
    for p in range(2, isqrt(high) + 1):
        if not composite[p]:
            for j in range(p * p, high + 1, p):
                composite[j] = 1
    return [p for p in range(low, high + 1) if not composite[p]]


def solve():
    limit = 9_999_999
    cutoff = 215  # 215**3 <= limit < 216**3.
    primes = primes_between(cutoff + 1, limit // (cutoff + 1))

    # A factor <= 215 forces n/phi(n) >= 215/214. Require a strict improvement.
    best, best_phi = cutoff, cutoff - 1
    for p in reversed(primes):
        if p * p > limit:
            continue
        if p * best_phi >= (p - 1) * best:
            break
        for q in primes:
            if q <= p:
                continue
            n = p * q
            if n > limit:
                break
            phi = (p - 1) * (q - 1)
            if n * best_phi >= best * phi or (n - phi) % 9:
                continue
            if sorted(str(n)) == sorted(str(phi)):
                best, best_phi = n, phi

    if best == cutoff:
        raise ValueError("No candidate below the ratio bound")
    return best


if __name__ == "__main__":
    print(solve())
