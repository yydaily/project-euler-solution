def solve(n, m):
    full, tail = divmod(n, 6 * m)
    counts = [0] * m
    counts[0] = 1
    prefix = 0
    for k in range(m if full else (tail + 5) // 6):
        block = (4*k + 1, 3*k + 1, k, 6*k + 3, k, 3*k + 3)
        for j, value in enumerate(block, 1):
            prefix = (prefix + value) % m
            counts[prefix] += full + (6*k + j <= tail)
    return sum(c * (c - 1) // 2 for c in counts)


if __name__ == "__main__":
    print(solve(10**12, 10**6))
