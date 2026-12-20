def counts(mod):
    # Before step m, prev = A(m-1), older = A(m-2).
    prev, older = 1, 0
    prefix = total = 1
    m = 0
    while True:
        m += 1
        current = (prefix-older) % mod
        prefix = (prefix+current) % mod
        total = 2*total % mod
        odd = (total-prefix) % mod
        yield 2*m, (odd+prev) % mod
        yield 2*m+1, odd
        older, prev = prev, current


if __name__ == "__main__":
    print(next(n for n, count in counts(10**6) if n > 42 and count == 0))
