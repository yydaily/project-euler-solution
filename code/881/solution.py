PRIMES = (2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47)


def search(i, limit, value, row, best, target):
    if row[len(row) // 2] >= target:
        return value
    if i == len(PRIMES):
        return best
    nxt = row.copy()
    for e in range(1, limit + 1):
        value *= PRIMES[i]
        if value >= best:
            break
        nxt.append(0)
        for j, count in enumerate(row):
            nxt[j + e] += count
        best = search(i + 1, e, value, nxt, best, target)
    return best


def solve():
    return search(0, 62, 1, [1], 2**63 - 1, 10000)


if __name__ == "__main__":
    print(solve())
