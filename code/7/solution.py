from math import ceil, isqrt, log

n = 10001
# Rosser and Schoenfeld's upper bound for the nth prime (n >= 6).
log_n = log(n)
limit = ceil(n * (log_n + log(log_n)))
root = isqrt(limit)

# Index i represents the odd number 2*i + 1.
composite = bytearray((limit + 1) // 2)
count = 1  # Count 2 separately.
for p in range(3, limit + 1, 2):
    if composite[p // 2]:
        continue
    count += 1
    if count == n:
        print(p)
        break
    if p <= root:
        for multiple in range(p * p, limit + 1, 2 * p):
            composite[multiple // 2] = 1
