limit = 28123
divisor_sums = [0] * (limit + 1)
for d in range(1, limit // 2 + 1):
    for multiple in range(2 * d, limit + 1, d):
        divisor_sums[multiple] += d

abundant = [n for n in range(1, limit + 1) if divisor_sums[n] > n]

# The list is sorted. Keep one order per pair, including equal terms.
can_be_sum = [False] * (limit + 1)
for a in abundant:
    for b in abundant:
        if b > a or a + b > limit:
            break
        can_be_sum[a + b] = True

print(sum(n for n in range(1, limit + 1) if not can_be_sum[n]))
