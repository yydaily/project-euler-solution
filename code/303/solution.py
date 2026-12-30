from functools import lru_cache


@lru_cache(None)
def quotient(n):
    if n <= 2:
        return 1
    # A multiple of 5 must end in zero. Remove that digit before searching.
    if n % 10 == 0:
        return quotient(n // 10)
    if n % 5 == 0:
        return 2 * quotient(n // 5)
    if n % 2 == 0:
        half = quotient(n // 2)
        if half % 2 == 0:
            return half // 2

    seen = bytearray(n)
    seen[1] = seen[2] = 1
    queue = [(1, 0), (2, 0)]
    for remainder, value in queue:
        digit, r = divmod(10 * remainder, n)
        q = 10 * value + digit
        # Three consecutive values share a quotient unless one is a multiple.
        if r == 0:
            return q
        if r + 2 >= n:
            return q + 1
        for child in (r, r + 1, r + 2):
            if not seen[child]:
                seen[child] = 1
                queue.append((child, q))


if __name__ == "__main__":
    print(sum(quotient(n) for n in range(1, 10001)))
