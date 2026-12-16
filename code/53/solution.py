def count_selections():
    limit = 1_000_000
    n, r, count = 100, 0, 0
    value = 1  # C(n, r)

    # Search the increasing half of each row, starting at the bottom.
    while 2 * r <= n:
        if value <= limit:
            value = value * (n - r) // (r + 1)  # C(n, r + 1)
            r += 1
        else:
            # By symmetry, every column from r through n - r qualifies.
            count += n - 2 * r + 1
            # Earlier columns cannot grow when n decreases, so keep r.
            value = value * (n - r) // n  # C(n - 1, r)
            n -= 1
    return count


if __name__ == "__main__":
    print(count_selections())
