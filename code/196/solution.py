from math import isqrt


def first(row):
    return row * (row - 1) // 2 + 1


def sieve(limit):
    prime = bytearray([1]) * (limit + 1)
    prime[:2] = bytes(2)
    for p in range(2, isqrt(limit) + 1):
        if prime[p]:
            prime[p * p::p] = bytes((limit - p * p) // p + 1)
    return [p for p in range(2, limit + 1) if prime[p]]


def row_sum(n, primes):
    # A triplet touching row n can span at most rows n-2 through n+2.
    low, high = first(max(1, n - 2)), first(n + 3)
    prime = bytearray([1]) * (high - low)
    if low == 1:
        prime[0] = 0
    for p in primes:
        if p * p >= high:
            break
        start = max(p * p, low + (-low) % p)
        prime[start - low::p] = bytes((high - 1 - start) // p + 1)

    def neighbours(row, col):
        for r in (row - 1, row, row + 1):
            offset = first(r) - low
            for c in range(max(0, col - 1), min(r, col + 2)):
                if (r != row or c != col) and prime[offset + c]:
                    yield r, c

    total = 0
    offset = first(n) - low
    col = prime.find(b'\x01', offset, offset + n) - offset
    while col >= 0:
        adjacent = list(neighbours(n, col))
        # The prime is either the centre or next to a centre.
        if len(adjacent) >= 2 or (adjacent and len(list(neighbours(*adjacent[0]))) >= 2):
            total += low + offset + col
        col = prime.find(b'\x01', offset + col + 1, offset + n) - offset
    return total


if __name__ == "__main__":
    rows = (5678027, 7208785)
    primes = sieve(isqrt(first(max(rows) + 3) - 1))
    print(sum(row_sum(row, primes) for row in rows))
