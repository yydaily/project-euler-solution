from math import isqrt


def primes_between(low, high):
    composite = bytearray(high + 1)
    for p in range(2, isqrt(high) + 1):
        if not composite[p]:
            composite[p * p :: p] = bytes([1]) * len(range(p * p, high + 1, p))
    return [p for p in range(low, high + 1) if not composite[p]]


def solve():
    limit = 9_999_999
    cutoff = 215  # 215**3 <= limit < 216**3.
    primes = primes_between(cutoff + 1, limit // (cutoff + 1))

    # A factor <= 215 forces n/phi(n) >= 215/214. Require a strict improvement.
    best, best_phi = cutoff, cutoff - 1
    high = 0
    for i in range(len(primes) - 1, -1, -1):
        p = primes[i]
        if p * p > limit:
            continue
        if p * best_phi >= (p - 1) * best:
            break
        # As p decreases, the largest feasible q never decreases.
        while high < len(primes) and p * primes[high] <= limit:
            high += 1
        for j in range(high - 1, i, -1):
            q = primes[j]
            n = p * q
            phi = (p - 1) * (q - 1)
            if n * best_phi >= best * phi:
                break  # Smaller q only increases the ratio.
            if (n - phi) % 9:
                continue
            if sorted(str(n)) == sorted(str(phi)):
                best, best_phi = n, phi
                break

    if best == cutoff:
        raise ValueError("No candidate below the ratio bound")
    return best


if __name__ == "__main__":
    print(solve())
