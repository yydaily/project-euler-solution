from array import array
from itertools import accumulate
from math import isqrt


def solve(limit):
    bound = isqrt(limit * limit // 3)
    # The lightest pair of squared split primes is 7^2 * 13^2.
    top = max(19, bound // (7 * 13)**2)
    # Only 6*i+1 can be a split prime. Every prime p > 3 has p^2 == 1 mod 6.
    root = isqrt(top)
    composite = bytearray(root + 1)
    size = (top - 1) // 6 + 1
    keep = bytearray(b"\x01") * size
    for p in range(2, root + 1):
        if composite[p]:
            continue
        if p * p <= root:
            composite[p*p::p] = b"\x01" * ((root - p*p) // p + 1)
        if p > 3:
            start = p * p // 6
            keep[start::p] = bytes(len(range(start, size, p)))
    primes = array('I', (6 * i + 1 for i in range(1, size) if keep[i]))

    cap = bound // (7**2 * 13**2 * 19)
    free = bytearray(b"\x01") * (cap + 1)
    free[0] = 0
    for p in primes:
        if p > cap:
            break
        free[p::p] = bytes(cap // p)
    prefix = array('I', accumulate(free))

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
