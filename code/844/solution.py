from math import isqrt

MOD = 1405695061


def small(k, n):
    seen = {1}

    def visit(row, squares):
        seen.add(row[-1])
        # The omitted coordinates are all ones.
        for i in range(-int(len(row) < k), len(row)-1):
            x = row[i] if i >= 0 else 1
            y = (squares-x*x)//x
            if y <= n:
                rest = row if i < 0 else row[:i]+row[i+1:]
                visit(rest+(y,), squares-x*x+y*y)

    if k-1 <= n:
        visit((k-1,), (k-1)**2+k-1)
    return sum(seen)


def cutoff(top, n, depth):
    lo, hi = 2, top+1
    while hi-lo > 1:
        k = (lo+hi)//2
        a, b = 1, k-1
        for _ in range(1, depth):
            a, b = b, k*b-a
        if b <= n:
            lo = k
        else:
            hi = k
    return lo


def prefix(k, depth):
    s = k*(k+1)//2
    if depth == 0:
        return k
    if depth == 1:
        return s
    if depth == 2:
        return k*(k+1)*(2*k+1)//6-k
    return s*s-2*s


def solve(top, n):
    bounds = [top]+[cutoff(top, n, d) for d in range(1, 4)]
    bounds.append(min(bounds[-1], isqrt(isqrt(n))+2))
    total = sum(small(k, n) for k in range(3, bounds[4]+1))
    for d in range(4):
        total += prefix(bounds[d], d)-prefix(bounds[d+1], d)
    return total % MOD


if __name__ == "__main__":
    print(solve(10**18, 10**18))
