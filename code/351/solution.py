def visible(n):
    if n < 2:
        return n
    # Sieve small totients, then turn them into prefix sums.
    bound = int(n**(2 / 3))
    small = list(range(bound + 1))
    for p in range(2, bound + 1):
        if small[p] == p:
            for k in range(p, bound + 1, p):
                small[k] -= small[k] // p
    for k in range(2, bound + 1):
        small[k] += small[k - 1]

    # large[d] stores F(n // d). Each dependency d*left is already known.
    large = [0] * (n // (bound + 1) + 1)
    for d in range(len(large) - 1, 0, -1):
        m = n // d
        total = m * (m + 1) // 2
        left = 2
        while left <= m:
            q = m // left
            right = m // q
            value = small[q] if q <= bound else large[d * left]
            total -= (right - left + 1) * value
            left = right + 1
        large[d] = total
    return large[1]


def hidden(n):
    return 6 * (n * (n + 1) // 2 - visible(n))


if __name__ == "__main__":
    print(hidden(100000000))
