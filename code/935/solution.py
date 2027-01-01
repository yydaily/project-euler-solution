from functools import lru_cache


small = [0]


def prepare(n):
    split = 1
    while split**3 < n:
        split += 1
    size = (n // split + 1) // 2
    # Entry i represents the odd number 2*i-1.
    small[:] = [0] * (size + 1)
    if size:
        small[1] = 1
    for i in range(1, size + 1):
        mu = small[i]
        if mu:
            step = 2*i-1
            for j in range(i+step, size+1, step):
                small[j] -= mu
        small[i] += small[i-1]


@lru_cache(None)
def odd_mertens(n):
    if (n+1)//2 < len(small):
        return small[(n+1)//2]
    total, i = 1, 3
    while i <= n:
        q = n // i
        count = (n // q - i) // 2 + 1
        idx = (q+1) // 2
        total -= count * (small[idx] if idx < len(small) else odd_mertens(q))
        i += 2*count
    return total


def count(limit, kind):
    total, i, prev = 0, 1, 0
    while i <= limit:
        q = limit // i
        t = q if kind == 1 else (q+1)//2 if kind == 2 else (q-1)//2
        if t < 2:
            break
        end = limit // q
        idx = (end+1) // 2
        curr = small[idx] if idx < len(small) else odd_mertens(end)
        total += (curr - prev) * (t*t//4)
        i, prev = (end+1) | 1, curr
    return total


def solve(n):
    prepare(n+1)
    return sum(count(n*g//4 + 1, g) for g in (1, 2, 4))


if __name__ == "__main__":
    print(solve(100000000))
