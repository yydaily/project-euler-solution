from math import isqrt

limit = 50_000_000
# Index i represents the odd number 2i + 1.
prime = bytearray(b'\x01') * (limit // 2)
prime[0] = 0
for p in range(3, isqrt(limit - 1) + 1, 2):
    if prime[p // 2]:
        start = p * p // 2
        prime[start::p] = bytes((len(prime) - 1 - start) // p + 1)

count = 2  # 4 and 16
count += prime[1::2].count(1)  # p = 3 mod 4
count += prime.count(1, 0, limit // 8)  # 4p < limit
count += prime.count(1, 0, limit // 32)  # 16p < limit
print(count)
