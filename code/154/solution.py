N = 200_000
BLOCK = 5**4


def digit_sums(base):
    sums = [0] * (N + 1)
    for i in range(1, N + 1):
        sums[i] = sums[i // base] + i % base
    return sums


def solve():
    binary = digit_sums(2)
    five = digit_sums(5)
    need2 = binary[N] + 12
    need5 = five[N] + 48
    total = 0

    # Split each exponent into a high part and four base-5 digits.
    for carry in range(3):
        low_sum = N % BLOCK + carry * BLOCK
        high_sum = N // BLOCK - carry
        groups = {}
        for a in range(BLOCK):
            for b in range(max(0, low_sum - a - BLOCK + 1), min(BLOCK, low_sum - a + 1)):
                c = low_sum - a - b
                weight = five[a] + five[b] + five[c]
                groups.setdefault(weight, []).append((a, b, c))

        for x in range(high_sum // 3 + 1):
            for y in range(x, (high_sum - x) // 2 + 1):
                z = high_sum - x - y
                threshold = need5 - five[x] - five[y] - five[z]
                u, v, w = x * BLOCK, y * BLOCK, z * BLOCK
                count = 0
                for weight, triples in groups.items():
                    if weight < threshold:
                        continue
                    for a, b, c in triples:
                        if binary[u + a] + binary[v + b] + binary[w + c] >= need2:
                            count += 1
                # Only the high parts were sorted. Low triples are ordered.
                total += count * (1 if x == z else 3 if x == y or y == z else 6)
    return total


if __name__ == "__main__":
    print(solve())
