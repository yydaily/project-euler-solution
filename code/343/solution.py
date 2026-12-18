def solve(limit):
    best = [0] * (limit + 1)
    for p in range(2, limit + 2):
        if best[p - 1] == 0:
            for i in range(p - 1, limit + 1, p):
                best[i] = p

    rest = [i * (i - 1) + 1 for i in range(limit + 1)]
    total = 0
    for i in range(1, limit + 1):
        p = rest[i]
        total += max(best[i], p) - 1
        if p == 1 or p > 2 * limit:
            continue
        # The two roots modulo p are i and 1-i. They coincide for p = 3.
        for start in (i + p, p + 1 - i):
            if start <= i:
                continue
            for j in range(start, limit + 1, p):
                if p > best[j]:
                    best[j] = p
                rest[j] //= p
                while rest[j] % p == 0:
                    rest[j] //= p
    return total


if __name__ == "__main__":
    print(solve(2000000))
