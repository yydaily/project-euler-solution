from math import isqrt


def primes_one_mod_four(bound):
    sieve = bytearray([1]) * (bound + 1)
    for p in range(2, isqrt(bound) + 1):
        if sieve[p]:
            sieve[p * p::p] = bytes((bound - p * p) // p + 1)
    return [p for p in range(5, bound + 1, 4) if sieve[p]]


def solve(limit):
    # The smallest core is 5^3 * 13^2 * 17.
    primes = primes_one_mod_four(limit // (5**3 * 13**2))
    bound = limit // (5**3 * 13**2 * 17)
    allowed = bytearray([1]) * (bound + 1)
    for p in primes:
        if p > bound:
            break
        allowed[p::p] = bytes(bound // p)
    prefix = [0] * (bound + 1)
    for i in range(1, bound + 1):
        prefix[i] = prefix[i - 1] + i * allowed[i]

    total = 0
    for a, b in ((10, 2), (7, 3), (3, 2)):
        for p in primes:
            power = p**a
            if power > limit:
                break
            for q in primes:
                base = power * q**b
                if base > limit:
                    break
                if p == q:
                    continue
                if a != 3:
                    total += base * prefix[limit // base]
                    continue
                # Only the (3, 2, 1) pattern needs a third prime.
                for r in primes:
                    core = base * r
                    if core > limit:
                        break
                    if r != p and r != q:
                        total += core * prefix[limit // core]
    return total


if __name__ == "__main__":
    print(solve(10**11))
