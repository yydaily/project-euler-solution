from math import gcd, isqrt


def solve(n):
    rows = [[] for _ in range(n+1)]
    for m in range(2, isqrt(2*n)+1):
        for t in range(1 + m % 2, m, 2):
            if gcd(m, t) != 1:
                continue
            a, b = m*m-t*t, 2*m*t
            side, offset = max(a, b), min(a, b)
            hyp = m*m+t*t
            for scale in range(1, n//side + 1):
                rows[scale*side].append((scale*offset, scale*hyp))

    total = 0
    for s, row in enumerate(rows):
        if not row:
            continue
        row.append((0, s))
        seen = set()
        for i, (p, a) in enumerate(row):
            for j in range(i+1):
                q, b = row[j]
                blocked = p*q + s*(p+q) >= s*s
                if blocked and p+q <= s:
                    seen.add(tuple(sorted((a, b, p+q))))
                if not blocked and ((p and (s-p)**2 < 2*s*q) or
                                    (q and (s-q)**2 < 2*s*p)):
                    continue
                r2 = (s-p)**2 + (s-q)**2
                r = isqrt(r2)
                if r*r == r2:
                    seen.add(tuple(sorted((a, b, r))))
        total += sum(map(sum, seen))
    return total


if __name__ == "__main__":
    print(solve(1000000))
