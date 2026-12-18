from math import isqrt
from bisect import bisect_right
from itertools import accumulate


def solve(limit):
    # A factor contributing three roots is either 9 or a prime 1 mod 3.
    bound = limit // (7 * 9 * 13 * 19)
    prime = bytearray([1]) * (bound + 1)
    for p in range(2, isqrt(bound) + 1):
        if prime[p]:
            prime[p*p::p] = bytes((bound - p*p) // p + 1)
    factors = [p for p in range(7, bound + 1, 3) if prime[p]]
    prefix = list(accumulate(factors, initial=0))
    cap = bound // 31
    allowed = bytearray([1]) * (cap + 1)
    for p in factors:
        if p > cap:
            break
        allowed[p::p] = bytes(cap // p)
    # With 9 already selected, extra factors of 3 are unrestricted.
    plain, with_nine = [0], [0]
    for i in range(1, cap + 1):
        value = i if allowed[i] else 0
        with_nine.append(with_nine[-1] + value)
        plain.append(plain[-1] + (value if i % 9 else 0))

    def search(start, remaining, budget, sums):
        total = 0
        for i in range(start, len(factors) - remaining + 1):
            p = factors[i]
            if p**remaining > budget:
                break
            if remaining == 1 and p*p > budget:
                # Larger primes occur only once. Sum equal quotients in blocks.
                while i < len(factors) and factors[i] <= budget:
                    q = budget // factors[i]
                    end = bisect_right(factors, budget // q, i)
                    total += (prefix[end] - prefix[i]) * sums[q]
                    i = end
                break
            power = p
            while power <= budget:
                q = budget // power
                total += power * (sums[q] if remaining == 1 else search(i+1, remaining-1, q, sums))
                power *= p
        return total

    return search(0, 5, limit, plain) + 9 * search(0, 4, limit // 9, with_nine)


if __name__ == "__main__":
    print(solve(10**11))
