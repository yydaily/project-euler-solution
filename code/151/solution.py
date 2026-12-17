from functools import cache


@cache
def expected(sheets):
    # Counts of A2, A3, A4 and A5.
    if sheets == (0, 0, 0, 1):
        return 0.0  # Exclude the last batch.
    total = sum(sheets)
    result = 1.0 if total == 1 else 0.0
    for i, count in enumerate(sheets):
        if not count:
            continue
        remaining = list(sheets)
        remaining[i] -= 1
        for j in range(i + 1, 4):
            remaining[j] += 1
        result += count / total * expected(tuple(remaining))
    return result


if __name__ == "__main__":
    print(f"{expected((1, 1, 1, 1)):.6f}")
