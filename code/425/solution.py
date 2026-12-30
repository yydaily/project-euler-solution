from array import array
from math import isqrt


def primes(limit):
    if limit >= 2:
        yield 2
    # Index i represents the odd number 2*i + 1.
    sieve = bytearray(b'\x01') * ((limit + 1) // 2)
    for p in range(3, isqrt(limit) + 1, 2):
        if sieve[p // 2]:
            first = p * p // 2
            sieve[first::p] = bytes((len(sieve) - first + p - 1) // p)
    i = sieve.find(1, 1)
    while i >= 0:
        yield 2 * i + 1
        i = sieve.find(1, i + 1)


def solve(limit):
    parent = array('I', [0]) * ((limit + 1) // 2)

    def root(x):
        while parent[x] != x:
            parent[x] = parent[parent[x]]
            x = parent[x]
        return x

    total = 0
    for p in primes(limit):
        if p == 2:
            continue
        # 3, 5 and 7 are the only neighbors of 2, represented by the root 1.
        index = p // 2
        if p < 10:
            parent[index] = 1
            continue
        parent[index] = leader = index
        place = 1
        while place <= p:
            base = p - p // place % 10 * place
            # For example, 103 cannot lose its 1 to become 03.
            if place > 1 and p // place < 10 and base < place // 10:
                base += place
            step = 1 if place == 1 else place // 2
            for q in range(base // 2, index, step):
                if parent[q]:
                    other = root(q)
                    if other < leader:
                        parent[leader] = other
                        leader = other
                    else:
                        parent[other] = leader
            place *= 10
        if leader != 1:
            total += p
    return total


if __name__ == "__main__":
    print(solve(10**7))
