def expected(size, p):
    q = 1 - p
    # A first group of size k cannot help once (k + p/q) q^k <= 1.
    bound = 1
    while bound < size and (bound + 1 + p / q) * q**(bound + 1) > 1:
        bound += 1

    clear = [q**i for i in range(bound + 1)]
    weighted = [0.0] * (bound + 1)
    cost = [0.0] * (size + 1)
    choices = [(1, 1.0)]
    for n in range(1, size + 1):
        if 1 < n <= bound:
            weighted[n] = 1 - clear[n] + min(
                weighted[k] + (1 - clear[k]) * cost[n-k] + clear[k] * weighted[n-k]
                for k in range(1, n))
        cost[n] = min(price + cost[n-k] for k, price in choices)
        # Keep a whole group only if it beats every split into smaller groups.
        if 1 < n <= bound and 1 + weighted[n] < cost[n]:
            cost[n] = 1 + weighted[n]
            choices.append((n, cost[n]))
    return cost[size]


if __name__ == "__main__":
    print(f"{sum(expected(10000, i / 100) for i in range(1, 51)):.6f}")
