MOD = 10**9 + 7
TAIL = 10**11
PERIOD = 15625000


def delta(x, width):
    digits = list(str(x).zfill(width))
    i = width - 2
    while i >= 0 and digits[i] >= digits[i + 1]:
        i -= 1
    if i < 0:
        return None
    j = width - 1
    while digits[j] <= digits[i]:
        j -= 1
    digits[i], digits[j] = digits[j], digits[i]
    digits[i+1:] = reversed(digits[i+1:])
    return int("".join(digits)) - x


def residues(x, n):
    seen, prefix = {}, [0]
    while x not in seen and len(seen) < n:
        seen[x] = len(seen)
        prefix.append((prefix[-1] + x) % MOD)
        x = (x*x + 2) % MOD
    if len(seen) == n:
        return prefix[-1]
    start = seen[x]
    cycles, rem = divmod(n - start, len(seen) - start)
    return prefix[start + rem] + cycles * (prefix[-1] - prefix[start])


def solve(n):
    x = total = 0
    for _ in range(min(5, n)):
        x = x*x + 2
        diff = delta(x, len(str(x)))
        if diff is not None:
            total += x + diff
    if n <= 5:
        return total % MOD

    n -= 5
    total += residues((x*x + 2) % MOD, n)
    cycles, rem = divmod(n, PERIOD)
    cache = [delta(i, 4) for i in range(10000)]
    start = x
    block = partial = 0
    for i in range(PERIOD):
        x = (x*x + 2) % TAIL
        diff = cache[x % 10000]
        if diff is None:
            diff = delta(x, 11)
            assert diff is not None
        block += diff
        if i + 1 == rem:
            partial = block
    assert x == start
    return (total + cycles * block + partial) % MOD


if __name__ == "__main__":
    print(solve(10000000000000000))
