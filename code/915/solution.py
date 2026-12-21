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


@lru_cache(None)
def coprime(n):
    count = n*n
    i = 2
    while i <= n:
        q = n // i
        j = n // q
        count -= (j - i + 1) * coprime(q)
        i = j + 1
    return count


def solve(n):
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
        total += coprime(q) * (prefix(j) - prefix(i - 1))
        i = j + 1
    return total % MOD


if __name__ == "__main__":
    print(solve(10**8))
