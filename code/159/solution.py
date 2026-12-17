def solve(limit):
    best = [0, 0] + [(n - 1) % 9 + 1 for n in range(2, limit)]
    # The larger factor b is already optimal when its turn arrives.
    for b in range(2, (limit - 1) // 2 + 1):
        score = best[b]
        for a in range(2, min(b, (limit - 1) // b) + 1):
            product = a * b
            candidate = best[a] + score
            if candidate > best[product]:
                best[product] = candidate
    return sum(best)


if __name__ == "__main__":
    print(solve(1_000_000))
