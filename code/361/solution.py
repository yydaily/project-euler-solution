from functools import lru_cache

MOD = 10**9
# Positions 0..5 cover all six triples. Their two alignments give all 5-bit words.
T = "0110100110010110"
ORDER = sorted(range(12), key=lambda i: T[i:i+5])


@lru_cache(None)
def total(n):
    """Number of positive terms with at most n bits."""
    if n <= 4:
        return (0, 1, 3, 6, 11)[n]
    m, odd = divmod(n, 2)
    w = 1 + 2 * odd
    return (4 - w) * total(m) + w * total(m + 1) - 4


def groups(n, prefix):
    previous = ""
    for i in ORDER:
        word = T[i:i+min(n, 5)]
        if word == previous or not word.startswith(prefix):
            continue
        previous = word
        if n <= 4:
            yield i, 1
        else:
            yield i, count((n + i % 2 + 1) // 2, T[i//2:i//2+3])


@lru_cache(None)
def count(n, prefix):
    return sum(size for _, size in groups(n, prefix))


def locate(n, prefix, rank):
    """Return a start in T for a one-based lexicographic rank."""
    for i, size in groups(n, prefix):
        if rank <= size:
            if n <= 4:
                return i
            parent = locate((n + i % 2 + 1) // 2, T[i//2:i//2+3], rank)
            return 2 * parent + i % 2
        rank -= size
    raise ValueError("invalid rank")


def first(n, zero=0, one=1, shift=2):
    # Each pair of blocks is the expansion of one symbol at the next level.
    if n == 0:
        return 0
    m = n // 2
    value = first(m, (zero * shift + one) % MOD, (one * shift + zero) % MOD,
                  shift * shift % MOD)
    if n % 2:
        block = one if bin(m).count("1") % 2 else zero
        value = (value * shift + block) % MOD
    return value


def term(rank):
    if rank == 0:
        return 0
    lo = hi = 1
    while total(hi) < rank:
        hi *= 2
    while lo < hi:
        mid = (lo + hi) // 2
        if total(mid) < rank:
            lo = mid + 1
        else:
            hi = mid
    start = locate(lo, "1", rank - total(lo - 1))
    return (first(start + lo) - first(start) * pow(2, lo, MOD)) % MOD


if __name__ == "__main__":
    print(f"{sum(term(10**k) for k in range(1, 19)) % MOD:09d}")
