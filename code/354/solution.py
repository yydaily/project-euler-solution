from itertools import accumulate
from math import isqrt


def solve(limit):
    bound = isqrt(limit * limit // 3)
    # The lightest pair of squared split primes is 7^2 * 13^2.
    top = max(19, bound // (7 * 13)**2)
    prime = bytearray(b"\x01") * (top + 1)
    for p in range(2, isqrt(top) + 1):
        if prime[p]:
            prime[p*p::p] = bytes((top - p*p) // p + 1)
    primes = [p for p in range(7, top + 1, 3) if prime[p]]

    cap = bound // (7**2 * 13**2 * 19)
    free = bytearray(b"\x01") * (cap + 1)
    free[0] = 0
    for p in primes:
        if p > cap:
            break
        free[p::p] = bytes(cap // p)
    prefix = list(accumulate(free))

    def count(b):
        total = 0
        for i, p in enumerate(primes):
            if p**4 > b:
                break
            for j in range(i + 1, len(primes)):
                q = primes[j]
                rest = b // (p*q)**2
                if rest < 7:
                    break
                for t in primes:
                    if t > rest:
                        break
                    if t != p and t != q:
                        total += prefix[rest // t]
        for a, e in ((12, 1), (7, 2)):
            for p in primes:
                if p**a > b:
                    break
                for q in primes:
                    x = p**a * q**e
                    if x > b:
                        break
                    if p != q:
                        total += prefix[b // x]
        return total

    return count(bound) + count(limit // 3)


if __name__ == "__main__":
    print(solve(500000000000))
