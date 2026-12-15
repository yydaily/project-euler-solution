limit = 100
grouped = set()
total = 0

for base in range(2, limit + 1):
    if base in grouped:
        continue
    if base * base > limit:
        total += limit - 1
        continue

    # For a = base**k, only the exponent k*b matters within this group.
    exponents = set()
    a, k = base, 1
    while a <= limit:
        grouped.add(a)
        exponents.update(k * b for b in range(2, limit + 1))
        a *= base
        k += 1
    total += len(exponents)

print(total)
