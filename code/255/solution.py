def steps(low, high, x):
    total = high - low + 1
    while low <= high:
        y = (x + (low + x - 1) // x) // 2
        last = min(high, (2 * y + 1 - x) * x)
        if y != x:
            if y * (y - 1) < low and last <= y * (y + 1):
                total += last - low + 1
            else:
                total += steps(low, last, y)
        low = last + 1
    return total


if __name__ == "__main__":
    print(f"{steps(10**13, 10**14 - 1, 7_000_000) / (9 * 10**13):.10f}")
