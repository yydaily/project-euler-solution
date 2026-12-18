def probability(k, n):
    # Initially all k defects land on distinct chips.
    term = 1.0
    for i in range(k):
        term *= (n - i) / n
    safe = term
    for pairs in range(k // 2):
        singles = k - 2 * pairs
        term *= singles * (singles - 1) / (2 * (pairs + 1) * (n - k + pairs + 1))
        safe += term
    return 1 - safe


if __name__ == "__main__":
    print(f"{probability(20000, 1000000):.10f}")
