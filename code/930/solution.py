from math import comb, cos, fsum, pi


def subtotal(n, limit):
    if limit < 2:
        return 0.0
    cost = [1 - cos(2*pi*min(k, n-k)/n) for k in range(n)]
    weight = [(r+1) * comb(limit+1, r+2) for r in range(limit)]
    # counts[r][s] counts choices of signs with sum s modulo n.
    counts = [[0] * n for _ in range(limit)]
    counts[0][0] = 1

    def terms(length, last, copies, gap, ways):
        row = counts[length]
        if length:
            factor = ways * weight[length]
            for s, count in enumerate(row):
                if count:
                    yield factor * count / (gap + cost[s])
        if length + 1 == limit:
            return
        nxt = counts[length+1]
        for k in range(last, n//2+1):
            for s in range(n):
                nxt[s] = row[s-k]
                if 2*k != n:
                    nxt[s] += row[(s+k) % n]
            count = copies + 1 if k == last else 1
            yield from terms(length+1, k, count, gap + cost[k],
                             ways * (length+1) // count)

    return fsum(terms(0, 1, 0, 0, 1))


def solve(n, m):
    return fsum(subtotal(i, m) for i in range(2, n+1))


if __name__ == "__main__":
    print(f"{solve(12, 12):.12e}".replace("e+", "e"))
