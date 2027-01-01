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
    base, high_mod, span = 10**6, TAIL // 10**6, 5000
    blocks, extra = divmod(rem, span)
    high, low = divmod(x, base)
    a, b = 1, 0
    fixed = partial = 0
    pending = []
    for i in range(1, span+1):
        # At this offset the high digits are a*initial_high+b modulo high_mod.
        carry, nxt = divmod(low*low+2, base)
        a, b = 2*low*a % high_mod, (2*low*b+carry) % high_mod
        low = nxt
        diff = delta(low, 6)
        if diff is None:
            pending.append((i, low, a, b))
        else:
            fixed += diff
        if i == extra:
            partial = fixed
    assert low == x % base
    block = fixed*(PERIOD//span)
    partial += fixed*blocks
    for j in range(PERIOD//span):
        for i, suffix, u, v in pending:
            diff = delta(((u*high+v) % high_mod)*base+suffix, 11)
            assert diff is not None
            block += diff
            if j < blocks or (j == blocks and i <= extra):
                partial += diff
        high = (a*high+b) % high_mod
    assert high == x//base
    return (total + cycles * block + partial) % MOD


if __name__ == "__main__":
    print(solve(10000000000000000))
