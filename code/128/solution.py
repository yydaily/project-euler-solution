from math import isqrt


def find_tile():
    rings = 100_000
    limit = 12 * rings + 5
    prime = bytearray(b'\x01') * (limit + 1)
    prime[0] = prime[1] = 0
    for p in range(2, isqrt(limit) + 1):
        if prime[p]:
            prime[p * p::p] = bytes((limit - p * p) // p + 1)

    count = 2  # Tiles 1 and 2
    for r in range(2, rings + 1):
        x = 6 * r
        if not prime[x - 1]:
            continue
        if prime[x + 1] and prime[2 * x + 5]:
            count += 1
            if count == 2000:
                return 3 * r * (r - 1) + 2
        if prime[x + 5] and prime[2 * x - 7]:
            count += 1
            if count == 2000:
                return 3 * r * (r + 1) + 1
    raise RuntimeError("Increase the ring limit")


print(find_tile())
