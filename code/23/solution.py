limit = 28123
divisor_sums = [0] * (limit + 1)
for d in range(1, limit // 2 + 1):
    for multiple in range(2 * d, limit + 1, d):
        divisor_sums[multiple] += d

abundant = 0
for n in range(1, limit + 1):
    if divisor_sums[n] > n:
        abundant |= 1 << n

# At least one term of a valid pair is at most limit // 2.
sums = 0
for a in range(1, limit // 2 + 1):
    if divisor_sums[a] > a:
        sums |= abundant << a

# Unpack once so each lookup, including later queries, is constant time.
bits = bin(sums)[2:].zfill(limit + 1)
can_be_sum = [bit == "1" for bit in bits[::-1][:limit + 1]]
print(sum(n for n in range(1, limit + 1) if not can_be_sum[n]))
