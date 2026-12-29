from collections import defaultdict

fifth_powers = [d**5 for d in range(10)]

# Split n into two blocks of at most three decimal digits.
base = 1000
power_sum = [0] * base
for i in range(1, base):
    power_sum[i] = power_sum[i // 10] + fifth_powers[i % 10]

limit = 6 * fifth_powers[9]
high_parts = defaultdict(list)
for a in range(limit // base + 1):
    high_parts[base * a - power_sum[a]].append(a)

total = 0
for b in range(base):
    for a in high_parts.get(power_sum[b] - b, ()):
        n = base * a + b
        if n >= 10:
            total += n

print(total)
