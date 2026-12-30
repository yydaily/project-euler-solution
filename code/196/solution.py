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
    low, high = first(max(1, n - 2)) | 1, first(n + 3)
    prime = bytearray([1]) * ((high - low + 1) // 2)
    if low == 1:
        prime[0] = 0
    for p in primes:
        if p == 2:
            continue
        if p * p >= high:
            break
        start = max(p * p, low + (-low) % p)
        if start % 2 == 0:
            start += p
        index = (start - low) // 2
        prime[index::p] = bytes((len(prime) - 1 - index) // p + 1)

    def neighbours(row, col):
        for r in (row - 1, row, row + 1):
            base = first(r)
            for c in range(max(0, col - 1), min(r, col + 2)):
                if r == row and c == col:
                    continue
                value = base + c
                if value == 2 or (value & 1 and prime[(value - low) // 2]):
                    yield r, c

    base = first(n)

    def prime_columns():
        if base <= 2 < base + n:
            yield 2 - base
        end = (base + n - low + 1) // 2
        index = prime.find(b'\x01', ((base | 1) - low) // 2, end)
        while index >= 0:
            yield low + 2 * index - base
            index = prime.find(b'\x01', index + 1, end)

    total = 0
    for col in prime_columns():
        adjacent = list(neighbours(n, col))
        # The prime is either the centre or next to a centre.
        if len(adjacent) >= 2 or (adjacent and len(list(neighbours(*adjacent[0]))) >= 2):
            total += base + col
    return total


if __name__ == "__main__":
    rows = (5678027, 7208785)
    primes = sieve(isqrt(first(max(rows) + 3) - 1))
    print(sum(row_sum(row, primes) for row in rows))
