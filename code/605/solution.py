def solve():
    n, k, mod = 10**8 + 7, 10**4 + 7, 10**8
    # D = 2^n-1 is 1 modulo n, so the fraction is reduced.
    assert pow(2, n, n) == 2
    d = pow(2, n, mod) - 1
    num = pow(2, n-k, mod) * ((k-1)*d+n)
    return num*d*d % mod


if __name__ == "__main__":
    print(f"{solve():08d}")
