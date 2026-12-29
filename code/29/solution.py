limit = 100

# Each group of k bases has the same set of exponents.
counts = [0]
exponents = set()
for k in range(1, limit.bit_length()):
    exponents.update(range(2 * k, limit * k + 1, k))
    counts.append(len(exponents))

grouped = set()
total = 0
for base in range(2, limit + 1):
    if base in grouped:
        continue
    k = 1
    a = base * base
    while a <= limit:
        grouped.add(a)
        k += 1
        a *= base
    total += counts[k]

print(total)
