def solve():
    by_prefix = [[] for _ in range(100)]
    starts = []
    for sides in range(3, 9):
        n = 1
        while True:
            value = n * ((sides - 2) * n - (sides - 4)) // 2
            if value >= 10000:
                break
            n += 1
            if value < 1000 or value % 100 < 10:
                continue
            if sides == 8:
                starts.append(value)
            else:
                by_prefix[value // 100].append((value, 1 << (sides - 3)))

    def extend(path, remaining):
        prefix = path[-1] % 100
        if not remaining:
            return sum(path) if prefix == path[0] // 100 else None

        for value, bit in by_prefix[prefix]:
            # A value such as 8128 can belong to more than one type.
            if remaining & bit and value not in path:
                result = extend(path + (value,), remaining ^ bit)
                if result is not None:
                    return result
        return None

    # Rotate the cycle to start with its octagonal number.
    for start in starts:
        result = extend((start,), (1 << 5) - 1)  # Types 3 through 7.
        if result is not None:
            return result
    raise ValueError("No cycle found")


if __name__ == "__main__":
    print(solve())
