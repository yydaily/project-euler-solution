def count_sums(target):
    ways = [1] + [0] * target
    # Exclude the single-part partition [target].
    for part in range(1, target):
        for total in range(part, target + 1):
            ways[total] += ways[total - part]
    return ways[target]


if __name__ == "__main__":
    print(count_sums(100))
