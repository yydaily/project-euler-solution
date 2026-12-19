def solve(k):
    mod = 17**7
    n = pow(10, k, 16 * 17**6)
    x = pow(2, n, mod)
    # For k >= 1 the actual index 10**k is even.
    return (6*x*x - 20*x + 14) * pow(15, -1, mod) % mod


if __name__ == "__main__":
    print(solve(10**18))
