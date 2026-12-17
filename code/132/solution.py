from math import isqrt

limit = 200_000
composite = bytearray(limit)
for p in range(2, isqrt(limit - 1) + 1):
    if not composite[p]:
        composite[p * p::p] = b'\x01' * ((limit - 1 - p * p) // p + 1)

total = count = 0
for p in range(2, limit):
    # p divides R(k) exactly when 9p divides 10^k - 1.
    if composite[p] or pow(10, 10**9, 9 * p) != 1:
        continue
    total += p
    count += 1
    if count == 40:
        print(total)
        break
else:
    raise RuntimeError("Increase the sieve limit")
