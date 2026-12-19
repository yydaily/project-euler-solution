from array import array
from math import isqrt


def primes(limit):
    sieve = bytearray(b'\x01') * (limit + 1)
    for i in range(2, isqrt(limit) + 1):
        if sieve[i]:
            sieve[i*i::i] = bytes((limit - i*i) // i + 1)
    p = sieve.find(1, 2)
    while p >= 0:
        yield p
        p = sieve.find(1, p + 1)


def solve(limit):
    parent = array('I', [0]) * (limit + 1)

    def root(x):
        while parent[x] != x:
            parent[x] = parent[parent[x]]
            x = parent[x]
        return x

    total = 0
    for p in primes(limit):
        parent[p] = leader = p
        place = 1
        while place <= p:
            base = p - p // place % 10 * place
            # For example, 103 cannot lose its 1 to become 03.
            if place > 1 and p // place < 10 and base < place // 10:
                base += place
            for q in range(base, p, place):
                if parent[q]:
                    other = root(q)
                    if other < leader:
                        parent[leader] = other
                        leader = other
                    else:
                        parent[other] = leader
            place *= 10
        if leader != 2:
            total += p
    return total


if __name__ == "__main__":
    print(solve(10**7))
