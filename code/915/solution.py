from functools import lru_cache

MOD = 123456789


def orbit(mod):
    seen = {}
    values = []
    x = 0
    while x not in seen:
        seen[x] = len(values)
        values.append(x)
        x = ((x - 1)**3 + 2) % mod
    return values, seen[x], len(values) - seen[x]


def prefix_table():
    outer, start, period = orbit(MOD)
    inner, first, length = orbit(period)
    cutoff, x = 0, 0
    while x < start or cutoff < first:
        cutoff += 1
        x = (x - 1)**3 + 2

    sums = [0]
    x = 0
    for i in range(1, cutoff + length):
        if i < cutoff:
            x = (x - 1)**3 + 2
            index = x
        else:
            residue = inner[first + (i - first) % length]
            index = start + (residue - start) % period
        sums.append((sums[-1] + outer[index]) % MOD)
    return sums, cutoff - 1, length


small = [0]


def prepare_counts(n):
    split = 1
    while split**3 < n:
        split += 1
    bound = n // split
    small[:] = range(bound + 1)
    for p in range(2, bound + 1):
        if small[p] == p:
            for k in range(p, bound + 1, p):
                small[k] -= small[k] // p
    # Extending the square to side k adds two copies of phi(k).
    for k in range(2, bound + 1):
        small[k] = small[k-1] + 2*small[k]


@lru_cache(None)
def coprime(n):
    bound = len(small) - 1
    if n <= bound:
        return small[n]
    count = n*n
    i = 2
    while i <= n:
        q = n // i
        j = n // q
        count -= (j - i + 1) * (small[q] if q <= bound else coprime(q))
        i = j + 1
    return count


def solve(n):
    prepare_counts(n)
    sums, offset, length = prefix_table()

    def prefix(x):
        if x <= offset:
            return sums[x]
        cycles, tail = divmod(x - offset, length)
        return (sums[offset + tail] + cycles * (sums[-1] - sums[offset])) % MOD

    total = 0
    i = 1
    while i <= n:
        q = n // i
        j = n // q
        count = small[q] if q < len(small) else coprime(q)
        total += count * (prefix(j) - prefix(i - 1))
        i = j + 1
    return total % MOD


if __name__ == "__main__":
    print(solve(10**8))
