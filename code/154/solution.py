N = 200_000
BLOCK = 5**3


def digit_sums(base):
    sums = [0] * (N + 1)
    for i in range(1, N + 1):
        sums[i] = sums[i // base] + i % base
    return sums


def solve():
    binary = bytes(digit_sums(2))
    five = digit_sums(5)
    need2 = binary[N] + 12
    need5 = five[N] + 48
    qualifies = bytes(score >= need2 for score in range(256))
    total = 0

    # Each low part fits in one byte. Table x maps a to s2(BLOCK*x + a).
    tables = [binary[i:i + BLOCK].ljust(256, b'\0') for i in range(0, N + 1, BLOCK)]
    for carry in range(min(2, N // BLOCK) + 1):
        low_sum = N % BLOCK + carry * BLOCK
        high_sum = N // BLOCK - carry
        groups = {}
        for a in range(BLOCK):
            for b in range(max(0, low_sum - a - BLOCK + 1), min(BLOCK, low_sum - a + 1)):
                c = low_sum - a - b
                weight = five[a] + five[b] + five[c]
                groups.setdefault(weight, []).append((a, b, c))

        # A sum of three digit counts fits in a byte, so lanes never carry.
        batches = []
        for weight, triples in groups.items():
            a, b, c = map(bytes, zip(*triples))
            batches.append((weight, a, b, c))
        max_weight = max(groups, default=-1)
        for x in range(high_sum // 3 + 1):
            for y in range(x, (high_sum - x) // 2 + 1):
                z = high_sum - x - y
                threshold = need5 - five[x] - five[y] - five[z]
                if threshold > max_weight:
                    continue
                count = 0
                for weight, a, b, c in batches:
                    if weight < threshold:
                        continue
                    scores = (int.from_bytes(a.translate(tables[x]), 'little')
                              + int.from_bytes(b.translate(tables[y]), 'little')
                              + int.from_bytes(c.translate(tables[z]), 'little'))
                    count += scores.to_bytes(len(a), 'little').translate(qualifies).count(1)
                # Only the high parts were sorted. Low triples are ordered.
                total += count * (1 if x == z else 3 if x == y or y == z else 6)
    return total


if __name__ == "__main__":
    print(solve())
