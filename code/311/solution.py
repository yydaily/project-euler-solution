from array import array
from bisect import bisect_right
from math import isqrt


def choose3(n):
    return n * (n - 1) * (n - 2) // 6


def solve(limit):
    cap = limit // 4
    root = isqrt(cap)
    # A final prime of exponent one can contribute only after a factor >= 25.
    bound = max(root, cap // 25)
    odd = bytearray(b"\x01") * ((bound + 1) // 2)
    for p in range(3, isqrt(bound) + 1, 2):
        if odd[p // 2]:
            start = p*p // 2
            odd[start::p] = bytes((len(odd) - 1 - start) // p + 1)
    primes = array('I', (p for p in range(5, bound + 1, 4) if odd[p // 2]))

    # A base is 2^e times the square of an odd number with no 1 mod 4 prime.
    allowed = bytearray(b"\x01") * (root + 1)
    for p in primes:
        if p > root:
            break
        allowed[p::p] = bytes(root // p)

    def extend(budget, start, product, parity):
        result = choose3((product + parity) // 2)
        if product >= 3:
            # Group all possible last primes of exponent one.
            result += choose3(product) * (bisect_right(primes, budget, start) - start)
        for i in range(start, len(primes)):
            p = primes[i]
            if p*p > budget:
                break
            # Its exponent-one leaf has already been counted by the parent.
            result += extend(budget // p, i + 1, 2 * product, parity) - choose3(product)
            left, exponent = budget // (p*p), 2
            while left:
                result += extend(left, i + 1, (exponent + 1) * product, parity)
                left //= p
                exponent += 1
        return result

    total = 0
    for t in range(1, root + 1, 2):
        if allowed[t]:
            budget, parity = cap // (t*t), 0
            while budget >= 25:
                total += extend(budget, 0, 1, parity)
                budget //= 2
                parity ^= 1
    return total


if __name__ == "__main__":
    print(solve(10**10))
