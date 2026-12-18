def solve():
    low, high = 1.001, 1.003
    for _ in range(45):
        r = (low + high) / 2
        x = r - 1
        # (s(5000) + 6*10^11) * (r - 1)^2
        value = 600_000_000_000 * x * x - 3 - 900 * x + (3 - 14100 * x) * r**5000
        if value > 0:
            low = r
        else:
            high = r
    return (low + high) / 2


if __name__ == "__main__":
    print(f"{solve():.12f}")
