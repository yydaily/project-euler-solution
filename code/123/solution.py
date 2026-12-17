limit = 250_000
threshold = 10**10
composite = bytearray(limit + 1)
n = 0
for p in range(2, limit + 1):
    if composite[p]:
        continue
    n += 1
    # For even n the remainder is 2. For odd n reduce 2n modulo p first.
    if n % 2 == 1 and (2 * n % p) * p > threshold:
        print(n)
        break
    if p * p <= limit:
        composite[p * p::p] = b'\x01' * ((limit - p * p) // p + 1)
else:
    raise RuntimeError("Increase the sieve limit")
